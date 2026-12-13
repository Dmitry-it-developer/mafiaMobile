package game

import (
	"errors"
	"fmt"
)

// ErrNoChange means a command was valid but changed nothing: callers skip
// saving and broadcasting.
var ErrNoChange = errors.New("no change")

// Error is a domain error with a stable machine-readable code and a
// human-readable Russian message that the client can show as is.
type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	// Field names the violated setting/input so the client can highlight it
	// (e.g. "mafia_count", "doctor_count", "players", "name", "night_seconds").
	Field string `json:"field,omitempty"`
}

func (e *Error) withField(f string) *Error {
	c := *e
	c.Field = f
	return &c
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

func newErr(code, msg string) *Error { return &Error{Code: code, Message: msg} }

func errf(code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// Error codes. Clients should branch on these, not on messages.
const (
	CodeRoomNotFound      = "room_not_found"
	CodeGameStarted       = "game_started"
	CodeRoomFull          = "room_full"
	CodeNameInvalid       = "name_invalid"
	CodeNameTaken         = "name_taken"
	CodeNotMember         = "not_member"
	CodeNotOwner          = "not_owner"
	CodeInvalidSettings   = "invalid_settings"
	CodeInvalidRoles      = "invalid_roles"
	CodeNotEnoughPlayers  = "not_enough_players"
	CodeWrongPhase        = "wrong_phase"
	CodeGamePaused        = "game_paused"
	CodeNotPlayer         = "not_player"
	CodeNotAlive          = "not_alive"
	CodeNoAction          = "no_action"
	CodeInvalidTarget     = "invalid_target"
	CodeConfirmRequired   = "confirm_required"
	CodeGameNotActive     = "game_not_active"
	CodeCannotKickSelf    = "cannot_kick_self"
	CodeNotPaused         = "not_paused"
	CodeAlreadyPaused     = "already_paused"
	CodeInvalidMode       = "invalid_mode"
	CodeOwnerCannotLeave  = "owner_cannot_leave"
	CodeAlreadyInRoom     = "already_in_room"
	CodeBadRequest        = "bad_request"
	CodeUnknownCommand    = "unknown_command"
	CodeInternal          = "internal"
	CodeUnauthorized      = "unauthorized"
	CodeUsernameTaken     = "username_taken"
	CodeInvalidCredential = "invalid_credentials"
	CodeValidation        = "validation_error"
	CodeNotFound          = "not_found"
)

var (
	ErrRoomNotFound     = newErr(CodeRoomNotFound, "Комната не найдена или уже закрыта")
	ErrGameStarted      = newErr(CodeGameStarted, "Игра уже началась, подключиться нельзя")
	ErrRoomFull         = newErr(CodeRoomFull, "Комната заполнена")
	ErrNameTaken        = &Error{Code: CodeNameTaken, Message: "Это имя уже занято в комнате, выберите другое", Field: "name"}
	ErrNotMember        = newErr(CodeNotMember, "Вы не состоите в этой комнате")
	ErrNotOwner         = newErr(CodeNotOwner, "Это может сделать только создатель комнаты")
	ErrNotInLobby       = newErr(CodeWrongPhase, "Доступно только в лобби до начала игры")
	ErrWrongPhase       = newErr(CodeWrongPhase, "Команда недоступна в текущей фазе")
	ErrGamePaused       = newErr(CodeGamePaused, "Игра на паузе")
	ErrNotPlayer        = newErr(CodeNotPlayer, "Ведущий не участвует в игровых действиях")
	ErrNotAlive         = newErr(CodeNotAlive, "Выбывшие игроки не могут совершать действия")
	ErrConfirmRequired  = newErr(CodeConfirmRequired, "Подтвердите завершение партии")
	ErrGameNotActive    = newErr(CodeGameNotActive, "Партия не идёт")
	ErrCannotKickSelf   = newErr(CodeCannotKickSelf, "Нельзя исключить самого себя")
	ErrNotPaused        = newErr(CodeNotPaused, "Игра не на паузе")
	ErrAlreadyPaused    = newErr(CodeAlreadyPaused, "Игра уже на паузе")
	ErrInvalidMode      = newErr(CodeInvalidMode, "Режим должен быть «player» или «host»")
	ErrOwnerCannotLeave = newErr(CodeOwnerCannotLeave, "Создатель не может покинуть идущую партию — завершите её")
)

// IsCode reports whether err is a *Error with the given code.
func IsCode(err error, code string) bool {
	e, ok := err.(*Error)
	return ok && e.Code == code
}
