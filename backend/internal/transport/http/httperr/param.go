package httperr

import "fmt"

type ParamType string

const (
	ParamTypeInt    ParamType = "int"
	ParamTypeBigInt ParamType = "bigint"
)

type InvalidParamError struct {
	Param    string
	Expected ParamType
}

func (e *InvalidParamError) Error() string {
	return fmt.Sprintf("invalid parameter %q: expected %s", e.Param, e.Expected)
}
