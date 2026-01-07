package task

import (
	"errors"
	"todo_api/internal/domain"
)

type CreateTaskUseCase struct {
	taskRepo domain.TaskRepository
}

func NewCreateTaskUseCase(repo domain.TaskRepository) *CreateTaskUseCase {
	return &CreateTaskUseCase{
		taskRepo: repo,
	}
}

func (c *CreateTaskUseCase) Create(name, description *string, userId *int) error {
	if userId == nil {
		return errors.New("invalid user id")
	}

	if name == nil {
		return errors.New("empty task name")
	}

	if description == nil {
		return errors.New("empty task description")
	}

	task := domain.Task{
		UserId:      *userId,
		TaskName:    *name,
		Description: *description,
		Flag:        domain.NotDone,
	}

	if err := c.taskRepo.SaveTask(task); err != nil {
		return err
	}

	return nil
}

func (c *CreateTaskUseCase) Get(userId, taskId int) (domain.Task, error) {
	task, err := c.taskRepo.GetTask(userId, taskId)
	if err != nil {
		return domain.Task{}, err
	}

	return task, nil
}

func (c *CreateTaskUseCase) GetAll(userId int) ([]domain.Task, error) {
	tasks, err := c.taskRepo.GetTasks(userId)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func (c *CreateTaskUseCase) Remove(taskId, userId int) error {
	if err := c.taskRepo.DeleteTask(taskId, userId); err != nil {
		return err
	}

	return nil
}

func (c *CreateTaskUseCase) Update(taskId, userId *int, name, description *string, flag *domain.Process) error {
	if taskId == nil {
		return errors.New("nil task id")
	}

	if userId == nil {
		return errors.New("nil user id")
	}

	task, err := c.taskRepo.GetTask(*userId, *taskId)
	if err != nil {
		return err
	}

	if name != nil {
		task.TaskName = *name
	}

	if description != nil {
		task.Description = *description
	}

	if flag != nil {
		task.Flag = *flag
	}

	if err = c.taskRepo.UpdateTask(task); err != nil {
		return err
	}

	return nil
}
