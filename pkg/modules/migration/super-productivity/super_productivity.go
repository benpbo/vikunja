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
	TagIds    []string `json:"tagIds"`
	ProjectId string   `json:"projectId"`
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
	labels := make(map[string]*models.Label)
	for _, tg := range backup.TagsCollection.Entities {
		log.Debugf(logPrefix+"Tag %s (%s)", tg.Title, tg.Id)
		labels[tg.Id] = &models.Label{
			Title: tg.Title,
		}
	}

	projects := make(map[string]*models.ProjectWithTasksAndBuckets, len(backup.ProjectsCollection.Entities))
	for i, p := range backup.ProjectsCollection.Entities {
		log.Debugf(logPrefix+"Project %s (%s)", p.Title, p.Id)
		project := models.ProjectWithTasksAndBuckets{
			Project: models.Project{
				ID:    0, // TODO: Determine id
				Title: p.Title,
			},
			Tasks: make([]*models.TaskWithComments, 0, len(p.TaskIds)),
		}

		for j, taskId := range p.TaskIds {
			spTask, ok := backup.TasksCollection.Entities[taskId]
			if !ok {
				log.Warningf(logPrefix+"Couldn't find project %s task with id %s", p.Title, taskId)
				continue
			}

			log.Debugf(logPrefix+"Task %s (%s): %+v", spTask.Title, spTask.Id, spTask)
			task := &models.TaskWithComments{
				Task: models.Task{
					Title:       spTask.Title,
					Description: spTask.Notes,
					Labels:      make([]*models.Label, 0, len(spTask.TagIds)),
				},
			}

			for k, tagId := range spTask.TagIds {
				task.Labels[k] = labels[tagId]
			}

			project.Tasks[j] = task
		}

		projects[i] = &project
	}

	p := slices.Collect(maps.Values(projects))

	return p
}
