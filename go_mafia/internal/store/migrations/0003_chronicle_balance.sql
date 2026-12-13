-- Number of players per game: lets the server compute real win rates per
-- role composition (balance advisor).
ALTER TABLE games ADD COLUMN players INT NOT NULL DEFAULT 0;
CREATE INDEX games_balance_idx ON games (players, status);

-- The story of the game with awards, stored with each history entry.
ALTER TABLE game_history ADD COLUMN chronicle JSONB;

-- Games finished before this migration: take the number of players from the
-- saved roster (the host does not play).
UPDATE games g SET players = sub.n
FROM (
    SELECT DISTINCT ON (game_id) game_id,
           (SELECT count(*) FROM jsonb_array_elements(roster) e WHERE NOT COALESCE((e->>'is_host')::bool, false)) AS n
    FROM game_history
    ORDER BY game_id
) sub
WHERE g.id = sub.game_id AND g.players = 0;
