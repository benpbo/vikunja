package superProductivity

import (
	"io"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
)

const logPrefix = "[Super Productivity File Import] "

type FileMigrator struct {
}

func (v *FileMigrator) Name() string {
	return "super-productivity"
}

func (v *FileMigrator) Migrate(user *user.User, file io.ReaderAt, size int64) error {
	log.Debugf(logPrefix+"Importing file of size %d bytes", size)
	return nil
}
