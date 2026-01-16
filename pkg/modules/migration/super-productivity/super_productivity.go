package superProductivity

import (
	"encoding/json"
	"io"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/user"
)

const logPrefix = "[Super Productivity File Import] "

type backup struct {
	Data backupData `json:"data"`
}

type backupData struct {
	TasksCollection    entityCollection[taskEntity]    `json:"task"`
	ProjectsCollection entityCollection[projectEntity] `json:"project"`
	TagsCollection     entityCollection[tagEntity]     `json:"tag"`
}

type entityCollection[T taskEntity | projectEntity | tagEntity] struct {
	Entities map[string]T `json:"entities"`
}

type taskEntity struct {
	Id        string   `json:"id"`
	Title     string   `json:"title"`
	Notes     string   `json:"notes"`
	TagIDs    []string `json:"tagIds"`
	ProjectID string   `json:"projectId"`
}

type projectEntity struct {
	Id      string   `json:"id"`
	Title   string   `json:"title"`
	TaskIds []string `json:"taskIds"`
}

type tagEntity struct {
	Id      string   `json:"id"`
	Title   string   `json:"title"`
	TaskIds []string `json:"taskIds"`
}

type FileMigrator struct {
}

func (v *FileMigrator) Name() string {
	return "super-productivity"
}

func (v *FileMigrator) Migrate(user *user.User, file io.ReaderAt, size int64) error {
	log.Debugf(logPrefix+"Importing file of size %d bytes", size)

	// Decode the JSON data
	var backup backup
	reader := io.NewSectionReader(file, 0, size)
	json.NewDecoder(reader).Decode(&backup)
	log.Debugf(logPrefix + "Decoded backup")

	// Log the imported data
	for _, t := range backup.Data.TasksCollection.Entities {
		log.Debugf(logPrefix+"Task %s (%s): %+v", t.Title, t.Id, t)
	}
	for _, p := range backup.Data.ProjectsCollection.Entities {
		log.Debugf(logPrefix+"Project %s (%s)", p.Title, p.Id)
	}
	for _, tg := range backup.Data.TagsCollection.Entities {
		log.Debugf(logPrefix+"Tag %s (%s)", tg.Title, tg.Id)
	}

	return nil
}
