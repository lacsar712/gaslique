package model

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidID       = errors.New("gaslique: invalid identifier")
	ErrNotFound        = errors.New("gaslique: entity not found")
	ErrConflict        = errors.New("gaslique: state conflict")
	ErrInterlock       = errors.New("gaslique: interlock denied")
	ErrMoistureHold    = errors.New("gaslique: moisture hold active")
	ErrAirflowSetpoint = errors.New("gaslique: airflow setpoint violation")
	ErrFanFault        = errors.New("gaslique: fan fault")
	ErrScheduleEmpty   = errors.New("gaslique: schedule empty")
	ErrGradient        = errors.New("gaslique: moisture gradient violation")
	ErrCryoDrift   = errors.New("gaslique: moisture drift exceeded")
	ErrColdTrip    = errors.New("gaslique: heat overtemperature")
	ErrLiqueHold    = errors.New("gaslique: gradient hold not satisfied")
	ErrContextCanceled = errors.New("gaslique: operation canceled")
)

type DomainError struct {
	Op   string
	Code string
	Err  error
}

func (e *DomainError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Err != nil {
		return fmt.Sprintf("gaslique %s [%s]: %v", e.Op, e.Code, e.Err)
	}
	return fmt.Sprintf("gaslique %s [%s]", e.Op, e.Code)
}

func (e *DomainError) Unwrap() error { return e.Err }

func Wrap(op, code string, err error) error {
	if err == nil {
		return nil
	}
	return &DomainError{Op: op, Code: code, Err: err}
}

func Is(err, target error) bool   { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }
