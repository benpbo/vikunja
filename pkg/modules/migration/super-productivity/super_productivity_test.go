package superProductivity

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertSuperProductivityToVikunja(t *testing.T) {
	spBackup := backupData{
		ProjectsCollection: entityCollection[projectEntity]{
			Entities: map[string]projectEntity{
				"proj1": {
					Id:      "proj1",
					Title:   "Project 1",
					TaskIds: []string{"task1"},
				},
			},
		},
		TasksCollection: entityCollection[taskEntity]{
			Entities: map[string]taskEntity{
				"task1": {
					Id:        "task1",
					Title:     "Task 1",
					ProjectId: "proj1",
					Notes:     "This is task 1",
					TagIds:    []string{"tag1", "tag2"},
				},
			},
		},
		TagsCollection: entityCollection[tagEntity]{
			Entities: map[string]tagEntity{
				"tag1": {
					Id:    "tag1",
					Title: "Tag 1",
				},
				"tag2": {
					Id:    "tag2",
					Title: "Tag 2",
				},
			},
		},
	}

	vikunjaTasks := convertSuperProductivityToVikunja(&spBackup)

	assert.Len(t, vikunjaTasks, 1)
	project := vikunjaTasks[0]
	assert.Equal(t, "Project 1", project.Title)

	assert.Len(t, project.Tasks, 1)
	task := project.Tasks[0]
	assert.Equal(t, "Task 1", task.Title)
	assert.Equal(t, "This is task 1", task.Description)

	assert.Len(t, task.Labels, 2)
	labels := task.Labels
	assert.Equal(t, "Tag 1", labels[0].Title)
	assert.Equal(t, "Tag 2", labels[1].Title)
}
