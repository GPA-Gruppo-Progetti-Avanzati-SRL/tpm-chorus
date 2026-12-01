package smperror_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-chorus/smperror"
	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-common/util"
	"github.com/stretchr/testify/require"
)

func TestWfError(t *testing.T) {

	se := smperror.NewExecutableError(
		smperror.WithError(errors.New("an error")),
		smperror.WithCategory(util.ErrorCategorySystem),
		smperror.WithErrorStatusCode(http.StatusAccepted),
		smperror.WithDescription("an error description"),
		smperror.WithErrorAmbit("ambit"),
		smperror.WithStep("step"),
	)

	b, err := json.Marshal(se)
	require.NoError(t, err)

	t.Log(string(b))

	if te, ok := errors.AsType[util.TpmError](se); ok {
		t.Log(te)
	}

}
