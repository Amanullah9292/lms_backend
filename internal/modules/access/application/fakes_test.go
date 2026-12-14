package application_test

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var errDirectory = errors.New("directory down")

type fakeUsers struct {
	ids map[string]bool
	err error
}

func (f fakeUsers) UserExists(_ context.Context, id string) (bool, error) {
	return f.ids[id], f.err
}

type fakeCampuses struct {
	codes map[string]bool
	err   error
}

func (f fakeCampuses) CampusExists(_ context.Context, code string) (bool, error) {
	return f.codes[code], f.err
}

var fixedNow = time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

func clock() time.Time { return fixedNow }

func sequentialIDs() func() string {
	n := 0
	return func() string {
		n++
		return fmt.Sprintf("id-%d", n)
	}
}
