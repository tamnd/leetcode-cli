package cli

import (
	"errors"

	"github.com/tamnd/leetcode-cli/leetcode"
)

func isNotFound(err error) bool {
	return errors.Is(err, leetcode.ErrNotFound)
}
