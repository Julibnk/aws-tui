package aws

import (
	"fmt"
)

func NewAwsError(srv string, op string, err error) AwsError {
	return AwsError{
		srv: srv,
		op:  op,
		err: err,
	}
}

func (e AwsError) Error() string {
	return fmt.Sprintf("%s:%s %v", e.srv, e.op, e.err)
}

// func (e AwsError) Log() {
// 	slog.Error(e.err.Error(), "srv", e.srv, "op", e.op)
// }

func (e *AwsError) Unwrap() error {
	return e.err
}

// Error for describing an aws client error
// srv: service
// op: operation
type AwsError struct {
	srv string
	op  string
	err error
}
