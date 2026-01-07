package mysql

import (
	"database/sql"
	"todo_api/internal/domain"
)

type MySqlTaskRepository struct {
	db *sql.DB

	domain.TaskRepository
}

func NewMySqlTaskRepository(db *sql.DB) *MySqlTaskRepository {
	return &MySqlTaskRepository{
		db: db,
	}
}

func (r *MySqlTaskRepository) SaveTask(task domain.Task) error {
	if _, err := r.db.Exec("insert into Tasks (user_id, name, description, flag) values(?,?,?,?)", task.UserId, task.TaskName, task.Description, task.Flag); err != nil {
		return err
	}

	return nil
}

func (r *MySqlTaskRepository) GetTasks(userId int) ([]domain.Task, error) {
	var tasks []domain.Task

	rows, err := r.db.Query("select id, user_id, name, description, flag from Tasks where user_id = ?", userId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var task domain.Task

	for rows.Next() {
		task = domain.Task{}
		err = rows.Scan(&task.Id, &task.UserId, &task.TaskName, &task.Description, &task.Flag)
		if err != nil {
			continue
		}

		tasks = append(tasks, task)
	}

	return tasks, nil
}

func (r *MySqlTaskRepository) GetTask(userId, taskId int) (domain.Task, error) {
	row := r.db.QueryRow("select id, user_id, name, description, flag from Tasks where id = ? and user_id = ?", taskId, userId)

	var task domain.Task
	err := row.Scan(&task.Id, &task.UserId, &task.TaskName, &task.Description, &task.Flag)
	if err != nil {
		return domain.Task{}, err
	}

	return task, nil
}

func (r *MySqlTaskRepository) UpdateTask(task domain.Task) error {
	_, err := r.db.Exec("update Tasks set name = ?, description = ?, flag = ? where id = ? and user_id = ?", task.TaskName, task.Description, task.Flag, task.Id, task.UserId)
	if err != nil {
		return err
	}

	return nil
}

func (r *MySqlTaskRepository) DeleteTask(taskId, userId int) error {
	_, err := r.db.Exec("delete from Tasks where id = ? and user_id = ?", taskId, userId)
	if err != nil {
		return err
	}

	return nil
}
