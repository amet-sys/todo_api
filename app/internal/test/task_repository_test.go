package test

import (
	"testing"
	"todo_api/internal/domain"
	"todo_api/internal/infrastructure/database"
	"todo_api/internal/infrastructure/repository/mysql"
)

var taskRepo = mysql.NewMySqlTaskRepository(database.ConnectMySQLDB("todo_api:12345678@tcp(localhost:3306)/todo_api_db"))

func TestSaveTask(t *testing.T) {
	task := domain.Task{
		UserId:      1,
		TaskName:    "Create todo api",
		Description: "i must create a todo api",
		Flag:        domain.NotDone,
	}

	if err := taskRepo.SaveTask(task); err != nil {
		t.Errorf("Have error in task saving: %s", err)
	}
}

func TestGetTasks(t *testing.T) {
	wantedTasks := []domain.Task{
		{
			UserId:      1,
			TaskName:    "Create todo api",
			Description: "i must create a todo api",
			Flag:        domain.NotDone,
		},
	}

	gettedTasks, err := taskRepo.GetTasks(1)
	if err != nil {
		t.Errorf("Have an error in tasks getting: %s", err)
	}

	for i := range gettedTasks {
		if gettedTasks[i] != wantedTasks[i] {
			t.Errorf("wanted %v, but getted %v", wantedTasks[i], gettedTasks[i])
		}
	}
}

func TestGetTask(t *testing.T) {
	wantedTask := domain.Task{
		UserId:      1,
		TaskName:    "Create todo api",
		Description: "i must create a todo api",
		Flag:        domain.NotDone,
	}

	gettedTask, err := taskRepo.GetTask(1, 1)
	if err != nil {
		t.Errorf("Have error in getting task: %s", err)
	}

	if gettedTask != wantedTask {
		t.Errorf("wanted %v, but getted %v", wantedTask, gettedTask)
	}
}

func TestUpdateTask(t *testing.T) {
	task := domain.Task{
		UserId:      1,
		TaskName:    "Create todo api",
		Description: "i must create a todo api",
		Flag:        domain.Done,
	}

	if err := taskRepo.UpdateTask(task); err != nil {
		t.Errorf("Have error with updating task: %s", err)
	}
}

func TestDeleteTask(t *testing.T) {
	if err := taskRepo.DeleteTask(1, 1); err != nil {
		t.Errorf("Have error with deleting task: %s", err)
	}
}
