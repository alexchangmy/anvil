package local

import (
	"github.com/alexchangmy/anvil/internal/filelock"
	"os"
)

func tryLock(file *os.File) (bool, error) { return filelock.Try(file) }
