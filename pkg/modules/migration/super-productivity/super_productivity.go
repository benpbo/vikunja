package superProductivity

import (
	"encoding/json"
	"io"
	"maps"
	"slices"

	"code.vikunja.io/api/pkg/log"
	"code.vikunja.io/api/pkg/models"
	"code.vikunja.io/api/pkg/modules/migration"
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

	vikunjaTasks := convertSuperProductivityToVikunja(&backup.Data)

	return migration.InsertFromStructure(vikunjaTasks, user)
}

func convertSuperProductivityToVikunja(backup *backupData) (result []*models.ProjectWithTasksAndBuckets) {
	projects := make(map[string]*models.ProjectWithTasksAndBuckets, len(backup.ProjectsCollection.Entities))
	for i, p := range backup.ProjectsCollection.Entities {
		log.Debugf(logPrefix+"Project %s (%s)", p.Title, p.Id)
		projects[i] = &models.ProjectWithTasksAndBuckets{
			Project: models.Project{
				ID:    0, // TODO: Determine id
				Title: p.Title,
			},
		}
	}

	// TODO: Set tasks to `projects[i].Tasks`
	for _, t := range backup.TasksCollection.Entities {
		log.Debugf(logPrefix+"Task %s (%s): %+v", t.Title, t.Id, t)
	}

	// TODO: For each task set labels based on tags
	for _, tg := range backup.TagsCollection.Entities {
		log.Debugf(logPrefix+"Tag %s (%s)", tg.Title, tg.Id)
	}

	p := slices.Collect(maps.Values(projects))

	return p
}
