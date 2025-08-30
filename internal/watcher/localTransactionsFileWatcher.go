// Implementation of the TransactionsWatcher that contains logic for file creation.
//
// Author: Jesús Cruz

package watcher

import (
	"fmt"
	"github.com/fsnotify/fsnotify"
	"log"
	"ms-p-platform-process-transactions/internal/constants"
	"ms-p-platform-process-transactions/internal/service"
	"time"
)

type LocalTransactionsFileWatcher struct {
	processor service.TransactionsFileProcessor
	filePath  string
}

// Constructor for dependency inyection.
func NewLocalTransactionsFileWatcher(r service.TransactionsFileProcessor, path string) service.TransactionsFileWatcher {
	return &LocalTransactionsFileWatcher{
		processor: r,
		filePath:  path,
	}
}

// StartTransactionsFileWatcher Method for directory watcher.
func (l *LocalTransactionsFileWatcher) StartTransactionsFileWatcher() error {

	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		return fmt.Errorf(constants.WATCHER_CREATE_ERROR, err)
	}

	defer func(watcher *fsnotify.Watcher) {
		err := watcher.Close()
		if err != nil {
			log.Println(err)
		}
	}(watcher)

	err = watcher.Add(l.filePath)
	if err != nil {
		log.Println(err)
		return fmt.Errorf(constants.ADD_DIRECTORY_ERROR, err)
	}

	log.Println(constants.WATCHING_DIRECTORY, l.filePath)

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return nil
			}
			if event.Op&fsnotify.Create == fsnotify.Create {
				time.Sleep(constants.INT_FIVE_HUNDRED * time.Millisecond)
				log.Println(constants.NEW_FILE_DETECTED, event.Name)
				go func() {
					err := l.processor.ProcessTransactionsFile(event.Name)
					if err != nil {
						log.Printf(constants.ERROR_MSG, err)
					}
				}()
			}

		case err, ok := <-watcher.Errors:
			if !ok {
				return nil
			}
			return fmt.Errorf(constants.WATCHER_ERROR, err)
		}
	}

}
