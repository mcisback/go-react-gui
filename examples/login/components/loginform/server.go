package loginform

import (
	"context"
	"errors"
	"strings"
	"time"
)

// login stands for a request to a server, which takes some time.
func login(ctx context.Context, email, password string) (user string, err error) {
	select {
	case <-time.After(600 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if password != "secret" {
		return "", errors.New("The password is wrong")
	}
	user, _, _ = strings.Cut(email, "@")
	return user, nil
}
