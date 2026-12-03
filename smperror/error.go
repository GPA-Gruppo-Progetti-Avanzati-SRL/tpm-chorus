package smperror

import (
	"encoding/json"
	"errors"
	"net/http"
	"text/template"
	"time"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-common/util"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-common/util/templateutil"
	"github.com/rs/zerolog/log"
)

const (
	ErrorDefaultMessage       = ""
	ErrorDefaultAmbit         = ""
	ServerErrorDefaultAmbit   = "system"
	ServerErrorDefaultMessage = "Server error"
	BadRequestDefaultAmbit    = "validation"
	BadRequestDefaultMessage  = "Validation error"
)

type Option func(executableError *WfError)

const (
	OnErrorLevelFatal  = "fatal"
	OnErrorLevelSystem = "system"
	OnErrorLevelError  = "error"
)

type WfError struct {
	StatusCode  int    `yaml:"-" mapstructure:"-" json:"-"`
	Ambit       string `yaml:"ambit,omitempty" mapstructure:"ambit,omitempty" json:"ambit,omitempty"`
	Step        string `yaml:"step,omitempty" mapstructure:"step,omitempty" json:"step,omitempty"`
	ErrCode     string `yaml:"code,omitempty" mapstructure:"code,omitempty" json:"code,omitempty"`
	Message     string `yaml:"message,omitempty" mapstructure:"message,omitempty" json:"message,omitempty"`
	Description string `yaml:"description,omitempty" mapstructure:"description,omitempty" json:"description,omitempty"`
	Ts          string `yaml:"timestamp,omitempty" mapstructure:"timestamp,omitempty" json:"timestamp,omitempty"`
	Category    string `yaml:"-" mapstructure:"-" json:"-"`
}

func WithErrorStatusCode(c int) Option {
	return func(e *WfError) {
		e.StatusCode = c
	}
}

func WithErrorAmbit(a string) Option {
	return func(e *WfError) {
		e.Ambit = a
	}
}

func WithCode(c string) Option {
	return func(e *WfError) {
		e.ErrCode = c
	}
}

func WithStep(s string) Option {
	return func(e *WfError) {
		e.Step = s
	}
}

func WithErrorMessage(m string) Option {
	return func(e *WfError) {
		e.Message = m
	}
}

func WithError(err error) Option {
	return func(e *WfError) {
		if smpErr, ok := errors.AsType[*WfError](err); ok {
			e.StatusCode = smpErr.StatusCode
			e.ErrCode = smpErr.ErrCode
			e.Ambit = smpErr.Ambit
			e.Step = smpErr.Step
			e.Message = smpErr.Message
			e.Description = smpErr.Description
			e.Category = smpErr.Category
		} else {
			e.Message = err.Error()
		}
	}
}

func WithDescription(m string) Option {
	return func(e *WfError) {
		e.Description = m
	}
}

func WithCategory(m string) Option {
	return func(e *WfError) {
		if m == "" || (m != OnErrorLevelFatal && m != OnErrorLevelSystem && m != OnErrorLevelError) {
			m = OnErrorLevelFatal
		}

		e.Category = m
	}
}

func NewExecutableError(opts ...Option) *WfError {
	err := &WfError{StatusCode: 0, Ambit: ErrorDefaultAmbit, Message: ErrorDefaultMessage}
	for _, o := range opts {
		o(err)
	}
	return err
}

func NewExecutableServerError(opts ...Option) *WfError {
	err := &WfError{StatusCode: http.StatusInternalServerError, Ambit: ServerErrorDefaultAmbit, Message: ServerErrorDefaultMessage}
	for _, o := range opts {
		o(err)
	}
	return err
}

func NewBadRequestError(opts ...Option) *WfError {
	err := &WfError{StatusCode: http.StatusBadRequest, Ambit: BadRequestDefaultAmbit, Message: BadRequestDefaultMessage}
	for _, o := range opts {
		o(err)
	}
	return err
}

// compile-time assertion that *WfError satisfies the util.TpmError interface.
var _ util.TpmError = &WfError{}

func (exe *WfError) GetStatusCode() int  { return exe.StatusCode }
func (exe *WfError) GetErrCode() string  { return exe.ErrCode }
func (exe *WfError) GetCategory() string { return exe.Category }
func (exe *WfError) GetTs() string       { return exe.Ts }

func (exe *WfError) ErrorPolicy(ps []util.OnCategoryErrorPolicy, defPolicy string) (string, error) {
	return util.ErrorPolicyByCategory(exe.Category, ps, defPolicy)
}

func (exe *WfError) Error() string {
	b, err := json.Marshal(exe)
	if err != nil {
		log.Err(err).Str("message", exe.Message).Int("status-code", exe.StatusCode).Msg("error in marshalling executable error")
		return err.Error()
	}

	return string(b)
}

func (exe *WfError) ToJSON(withTemplate []byte) ([]byte, error) {

	exe.Ts = time.Now().Format(time.RFC3339)
	var jsn []byte
	var err error
	if len(withTemplate) > 0 {
		m := map[string]interface{}{
			"ambit":       util.JSONEscape(exe.Ambit, false),
			"message":     util.JSONEscape(exe.Message, false),
			"code":        util.JSONEscape(exe.ErrCode, false),
			"description": util.JSONEscape(exe.Description, false),
			"step":        util.JSONEscape(exe.Step, false),
			"ts":          exe.Ts,
		}

		var t *template.Template
		t, err = templateutil.Parse([]templateutil.Info{{Name: "example-resp", Content: string(withTemplate)}}, nil)
		if err == nil {
			jsn, err = templateutil.Process(t, m, false)
			if err == nil {
				return jsn, nil
			}
		}
	}

	if len(jsn) == 0 {
		jsn, err = json.Marshal(exe)
		if err != nil {
			return nil, err
		}
	}

	return jsn, nil
}
