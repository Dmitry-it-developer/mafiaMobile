package store

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gomafia/server/internal/game"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres connects and applies pending migrations.
func NewPostgres(ctx context.Context, dsn string) (*Postgres, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	p := &Postgres{pool: pool}
	if err := p.migrate(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return p, nil
}

func (p *Postgres) migrate(ctx context.Context) error {
	conn, err := p.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	// Serialize migrations between several instances.
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(727274)`); err != nil {
		return err
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock(727274)`)

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		version := strings.TrimSuffix(strings.TrimPrefix(f, "migrations/"), ".sql")
		var exists bool
		if err := conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		sqlText, err := migrationsFS.ReadFile(f)
		if err != nil {
			return err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(sqlText)); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("%s: %w", f, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO schema_migrations(version) VALUES ($1)`, version); err != nil {
			tx.Rollback(ctx)
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
	}
	return nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && (constraint == "" || pgErr.ConstraintName == constraint)
}

func (p *Postgres) CreateUser(ctx context.Context, username, hash string) (User, error) {
	u := User{Username: username, PasswordHash: hash}
	err := p.pool.QueryRow(ctx,
		`INSERT INTO users (username, password_hash) VALUES ($1, $2) RETURNING id, created_at`,
		username, hash).Scan(&u.ID, &u.CreatedAt)
	if isUniqueViolation(err, "users_username_lower_idx") {
		return User{}, ErrUsernameTaken
	}
	return u, err
}

func (p *Postgres) CreateGuest(ctx context.Context) (User, error) {
	u := User{IsGuest: true}
	err := p.pool.QueryRow(ctx, `INSERT INTO users (is_guest) VALUES (true) RETURNING id, created_at`).Scan(&u.ID, &u.CreatedAt)
	return u, err
}

func (p *Postgres) SetCredentials(ctx context.Context, id int64, username, hash string) (User, error) {
	u, err := p.scanUser(p.pool.QueryRow(ctx,
		`UPDATE users SET username=$2, password_hash=$3, is_guest=false WHERE id=$1 AND is_guest
		 RETURNING `+userCols, id, username, hash))
	if isUniqueViolation(err, "users_username_lower_idx") {
		return User{}, ErrUsernameTaken
	}
	if errors.Is(err, ErrNotFound) {
		if _, e := p.UserByID(ctx, id); e == nil {
			return User{}, ErrNotGuest
		}
	}
	return u, err
}

const userCols = `id, COALESCE(username, ''), COALESCE(password_hash, ''), is_guest, created_at`

func (p *Postgres) scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.IsGuest, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (p *Postgres) UserByUsername(ctx context.Context, username string) (User, error) {
	return p.scanUser(p.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE lower(username) = lower($1)`, username))
}

func (p *Postgres) UserByID(ctx context.Context, id int64) (User, error) {
	return p.scanUser(p.pool.QueryRow(ctx,
		`SELECT `+userCols+` FROM users WHERE id = $1`, id))
}

func (p *Postgres) CreateRoom(ctx context.Context, r *game.Room) error {
	return pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error {
		settings, _ := json.Marshal(r.Settings)
		err := tx.QueryRow(ctx,
			`INSERT INTO rooms (code, owner_id, owner_mode, status, settings, state, version)
			 VALUES ($1, $2, $3, $4, $5, '{}', $6) RETURNING id`,
			r.Code, r.OwnerID, r.OwnerMode, r.Status, settings, r.Version).Scan(&r.ID)
		if isUniqueViolation(err, "rooms_active_code_idx") {
			return ErrCodeTaken
		}
		if err != nil {
			return err
		}
		return p.saveTx(ctx, tx, r)
	})
}

func (p *Postgres) SaveRoom(ctx context.Context, r *game.Room) error {
	// Remember fields we may set, to undo them if the transaction fails.
	var gameID int64
	var histSaved bool
	if r.Game != nil {
		gameID, histSaved = r.Game.ID, r.Game.HistorySaved
	}
	err := pgx.BeginFunc(ctx, p.pool, func(tx pgx.Tx) error { return p.saveTx(ctx, tx, r) })
	if err != nil && r.Game != nil {
		r.Game.ID, r.Game.HistorySaved = gameID, histSaved
	}
	return err
}

func (p *Postgres) saveTx(ctx context.Context, tx pgx.Tx, r *game.Room) error {
	g := r.Game
	if g != nil && g.ID == 0 {
		settings, _ := json.Marshal(r.Settings)
		if err := tx.QueryRow(ctx,
			`INSERT INTO games (room_id, status, settings, started_at, players) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			r.ID, g.Status, settings, g.StartedAt, len(r.Players())).Scan(&g.ID); err != nil {
			return fmt.Errorf("insert game: %w", err)
		}
	}
	if g != nil && g.Status != game.GameActive && !g.HistorySaved {
		if _, err := tx.Exec(ctx,
			`UPDATE games SET status=$2, winner=NULLIF($3, ''), rounds=$4, ended_at=$5 WHERE id=$1`,
			g.ID, g.Status, string(g.Winner), g.Round, g.EndedAt); err != nil {
			return fmt.Errorf("update game: %w", err)
		}
		for _, h := range r.HistoryRecords() {
			roster, _ := json.Marshal(h.Roster)
			chron, _ := json.Marshal(h.Chronicle)
			if _, err := tx.Exec(ctx,
				`INSERT INTO game_history (game_id, user_id, room_code, name, role, result, winner, status,
				   rounds, started_at, ended_at, duration_seconds, roster, chronicle)
				 VALUES ($1,$2,$3,$4,NULLIF($5,''),$6,NULLIF($7,''),$8,$9,$10,$11,$12,$13,$14)
				 ON CONFLICT (game_id, user_id) DO NOTHING`,
				h.GameID, h.UserID, h.RoomCode, h.Name, string(h.Role), h.Result, string(h.Winner), h.Status,
				h.Rounds, h.StartedAt, h.EndedAt, h.DurationSeconds, roster, chron); err != nil {
				return fmt.Errorf("insert history: %w", err)
			}
		}
		g.HistorySaved = true
	}
	state, err := json.Marshal(r)
	if err != nil {
		return err
	}
	settings, _ := json.Marshal(r.Settings)
	if _, err := tx.Exec(ctx,
		`UPDATE rooms SET owner_mode=$2, status=$3, settings=$4, state=$5, version=$6, updated_at=now() WHERE id=$1`,
		r.ID, r.OwnerMode, r.Status, settings, state, r.Version); err != nil {
		return fmt.Errorf("update room: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM room_members WHERE room_id=$1`, r.ID); err != nil {
		return err
	}
	if r.IsActive() {
		for _, m := range r.Members {
			_, err := tx.Exec(ctx,
				`INSERT INTO room_members (room_id, user_id, name, is_host, joined_at) VALUES ($1,$2,$3,$4,$5)`,
				r.ID, m.UserID, m.Name, m.IsHost, m.JoinedAt)
			if isUniqueViolation(err, "room_members_user_idx") {
				return ErrUserInOtherRoom
			}
			if isUniqueViolation(err, "room_members_name_idx") {
				return ErrNameConflict
			}
			if err != nil {
				return fmt.Errorf("insert member: %w", err)
			}
		}
	}
	return nil
}

func (p *Postgres) ActiveRooms(ctx context.Context) ([]*game.Room, error) {
	rows, err := p.pool.Query(ctx, `SELECT state FROM rooms WHERE status IN ('lobby','playing')`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*game.Room
	for rows.Next() {
		var data []byte
		if err := rows.Scan(&data); err != nil {
			return nil, err
		}
		var r game.Room
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, rows.Err()
}

const historyCols = `game_id, user_id, room_code, name, COALESCE(role,''), result, COALESCE(winner,''), status,
	rounds, started_at, ended_at, duration_seconds, roster, chronicle`

func scanHistory(row pgx.Row) (game.HistoryRecord, error) {
	var h game.HistoryRecord
	var role, winner, status string
	var roster, chron []byte
	err := row.Scan(&h.GameID, &h.UserID, &h.RoomCode, &h.Name, &role, &h.Result, &winner, &status,
		&h.Rounds, &h.StartedAt, &h.EndedAt, &h.DurationSeconds, &roster, &chron)
	if err != nil {
		return h, err
	}
	h.Role, h.Winner, h.Status = game.Role(role), game.Side(winner), game.GameStatus(status)
	if err := json.Unmarshal(roster, &h.Roster); err != nil {
		return h, err
	}
	if len(chron) > 0 && string(chron) != "null" {
		if err := json.Unmarshal(chron, &h.Chronicle); err != nil {
			return h, err
		}
	}
	return h, nil
}

func (p *Postgres) History(ctx context.Context, uid int64, limit, offset int) ([]game.HistoryRecord, int, error) {
	var total int
	if err := p.pool.QueryRow(ctx, `SELECT count(*) FROM game_history WHERE user_id=$1`, uid).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := p.pool.Query(ctx,
		`SELECT `+historyCols+` FROM game_history WHERE user_id=$1 ORDER BY ended_at DESC, id DESC LIMIT $2 OFFSET $3`,
		uid, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []game.HistoryRecord{}
	for rows.Next() {
		h, err := scanHistory(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, h)
	}
	return out, total, rows.Err()
}

func (p *Postgres) HistoryEntry(ctx context.Context, uid, gameID int64) (game.HistoryRecord, error) {
	h, err := scanHistory(p.pool.QueryRow(ctx,
		`SELECT `+historyCols+` FROM game_history WHERE user_id=$1 AND game_id=$2`, uid, gameID))
	if errors.Is(err, pgx.ErrNoRows) {
		return h, ErrNotFound
	}
	return h, err
}

func (p *Postgres) CompositionStats(ctx context.Context, players int) ([]game.CompositionStat, error) {
	rows, err := p.pool.Query(ctx, `
		SELECT (settings->>'mafia_count')::int, (settings->>'doctor_count')::int,
		       count(*), count(*) FILTER (WHERE winner = 'mafia')
		FROM games WHERE status = 'finished' AND players = $1
		GROUP BY 1, 2`, players)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []game.CompositionStat
	for rows.Next() {
		s := game.CompositionStat{Players: players}
		if err := rows.Scan(&s.Mafia, &s.Doctors, &s.Games, &s.MafiaWins); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (p *Postgres) Ping(ctx context.Context) error { return p.pool.Ping(ctx) }
func (p *Postgres) Close()                         { p.pool.Close() }
