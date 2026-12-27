package handle

import (
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/xujintao/balgass/src/server-game/game/model"
	"gorm.io/gorm"
)

func init() {
	mapConfigErrors = make(map[int]*ConfigError)
	for _, v := range configErrors {
		s := v.service
		if dup, ok := mapConfigErrors[s]; ok {
			slog.Error("duplicated config error",
				"service", dup.service, "description", dup.Description)
			os.Exit(1)
		}
		mapConfigErrors[s] = v
	}
}

func MakeError(service int, err error) *ConfigError {
	if service == CommandExec && err != nil {
		switch {
		case errors.Is(err, model.ErrAccountLimitReached):
			return &ConfigError{service: service, Code: http.StatusConflict, ErrorCode: "ACCOUNT_LIMIT_REACHED", Description: "account limit reached", err: err}
		case errors.Is(err, gorm.ErrDuplicatedKey):
			return &ConfigError{service: service, Code: http.StatusConflict, ErrorCode: "ACCOUNT_EXISTS", Description: "account already exists", err: err}
		case errors.Is(err, gorm.ErrRecordNotFound):
			return &ConfigError{service: service, Code: http.StatusNotFound, ErrorCode: "ACCOUNT_NOT_FOUND", Description: "account not found", err: err}
		case errors.Is(err, model.ErrAccountForbidden):
			return &ConfigError{service: service, Code: http.StatusForbidden, ErrorCode: "ACCOUNT_FORBIDDEN", Description: "account forbidden", err: err}
		case errors.Is(err, model.ErrInvalidAccountInput):
			return &ConfigError{service: service, Code: http.StatusBadRequest, ErrorCode: "INVALID_INPUT", Description: "invalid command input", err: err}
		}
	}
	ce, ok := mapConfigErrors[service]
	if !ok {
		slog.Error("cannot find config error", "service", service)
		return MakeError(Unknown, err)
	}
	copied := *ce
	copied.err = err
	return &copied
}

var mapConfigErrors map[int]*ConfigError

type ConfigError struct {
	service     int
	Code        int
	ErrorCode   string
	Description string
	err         error
}

func (ce *ConfigError) Error() string {
	if ce.err == nil {
		return ce.Description
	}
	return ce.err.Error()
}

const (
	Unknown int = iota
	CommandBind
	CommandValidate
	CommandInInvalid
	CommandExec
)

var configErrors = [...]*ConfigError{
	{Unknown, 500, "INTERNAL_ERROR", "Internal server error", nil},
	{CommandBind, 400, "INVALID_INPUT", "command body failed", nil},
	{CommandValidate, 400, "INVALID_INPUT", "command validate failed", nil},
	{CommandInInvalid, 400, "INVALID_INPUT", "command in field is invalid", nil},
	{CommandExec, 500, "COMMAND_FAILED", "command exec failed", nil},
}
