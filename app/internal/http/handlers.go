package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"todo_api/internal/domain"
	"todo_api/internal/usecase/auth"
	"todo_api/internal/usecase/task"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	login  auth.LoginUseCase
	reg    auth.RegistrationUseCase
	authed auth.AuthenticatedUseCase

	task task.CreateTaskUseCase
}

func HandlersInit(login auth.LoginUseCase, reg auth.RegistrationUseCase, authed auth.AuthenticatedUseCase, task task.CreateTaskUseCase) *Handlers {
	return &Handlers{
		login:  login,
		reg:    reg,
		authed: authed,

		task: task,
	}
}

func (h *Handlers) Home(c *gin.Context) {
	token, err := c.Cookie("token")
	if err != nil {
		c.HTML(http.StatusOK, "main", "")
		return
	}

	user, err := h.authed.GetDataFromToken(token)
	if err != nil {
		c.HTML(http.StatusOK, "home", gin.H{
			"Tasks": []domain.Task{},
			"User":  user,
		})
		return
	}

	tasks, err := h.task.GetAll(user.UserId)
	if err != nil || len(tasks) < 1 {
		c.HTML(http.StatusOK, "home", gin.H{
			"Tasks": tasks,
			"User":  user,
		})
		return
	}

	c.HTML(http.StatusOK, "home", gin.H{
		"Tasks": tasks,
		"User":  user,
	})
}

func (h *Handlers) Registration(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		c.HTML(http.StatusOK, "registration", "")
		return
	}

	var (
		err     error
		request struct {
			Email    string `form:"email"`
			Name     string `form:"name"`
			Password string `form:"password"`
		}
	)

	if err = c.Bind(&request); err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	if token, err := h.reg.Execute(request.Email, request.Name, request.Password, ""); err == nil {
		c.SetCookie("token", token, 3600, "/", "localhost", false, true)

		c.Redirect(http.StatusSeeOther, "/")
		return
	} else {
		log.Printf("Ошибка во время регистрации: %s", err)
	}

	c.JSON(http.StatusConflict, gin.H{
		"error": "Регистрация не удалась",
	})
}

func (h *Handlers) Login(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		c.HTML(http.StatusOK, "login", "")
		return
	}

	var (
		request struct {
			Email    string `form:"email"`
			Password string `form:"password"`
		}
		err error
	)
	if err = c.Bind(&request); err != nil {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	if token, err := h.login.Execute(request.Email, request.Password); err == nil {
		c.SetCookie("token", token, 3600, "/", "localhost", false, true)

		c.Redirect(http.StatusSeeOther, "/")
		return
	} else {
		log.Printf("Ошибка во время авторизации: %s", err)
	}

	c.JSON(http.StatusConflict, gin.H{
		"error": "Авторизация не удалась",
	})
}

func (h *Handlers) Logout(c *gin.Context) {
	token, err := c.Cookie("token")
	if err != nil {
		c.HTML(http.StatusOK, "index", "")
		return
	}

	if err = h.authed.RemoveToken(token); err != nil {
		c.JSON(http.StatusConflict, "Не удалось разлогиниться")
		return
	}

	c.SetCookie("token", "", -1, "/", "localhost", false, true)
	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handlers) UpdateIcon(c *gin.Context) {
	email := c.Param("email")

	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}

	path := "/avatars/" + email + "/" + file.Filename
	err = c.SaveUploadedFile(file, "."+path)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}

	if err = h.authed.UpdateUser(&email, nil, &path); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err,
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handlers) CreateTask(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		c.HTML(http.StatusOK, "task_creation", "")
		return
	}

	var (
		request struct {
			TaskName    string `form:"task_name"`
			Description string `form:"description"`
		}
		err error
	)

	if err = c.Bind(&request); err != nil || request.TaskName == "" || request.Description == "" {
		c.JSON(http.StatusBadRequest, err)
		return
	}

	token, _ := c.Cookie("token")

	userData, _ := h.authed.GetDataFromToken(token)

	if err = h.task.Create(&request.TaskName, &request.Description, &userData.UserId); err != nil {
		c.JSON(http.StatusConflict, gin.H{
			"error": fmt.Errorf("Ошибка создания задачи: %s", err),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handlers) DeleteTask(c *gin.Context) {
	userId, _ := strconv.Atoi(c.Param("userId"))
	taskId, _ := strconv.Atoi(c.Param("taskId"))

	if err := h.task.Remove(taskId, userId); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Errorf("не удалось удалить задачу: %s", err),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handlers) UpdateTask(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		userId, _ := strconv.Atoi(c.Param("userId"))
		taskId, _ := strconv.Atoi(c.Param("taskId"))

		task, err := h.task.Get(userId, taskId)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": fmt.Errorf("задача не была найдена: %s", err),
			})
			return
		}

		c.HTML(http.StatusOK, "update-task", gin.H{
			"Task": task,
		})
		return
	}

	userId, _ := strconv.Atoi(c.Param("userId"))
	taskId, _ := strconv.Atoi(c.Param("taskId"))

	var (
		err     error
		request struct {
			TaskName    string         `form:"task_name"`
			Description string         `form:"description"`
			Flag        domain.Process `form:"flag"`
		}
	)

	if err = c.Bind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Errorf("не удалось обновить задачу: %s", err),
		})
		return
	}

	if err = h.task.Update(&taskId, &userId, &request.TaskName, &request.Description, &request.Flag); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Errorf("не удалось обновить задачу: %s", err),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}

func (h *Handlers) UpdateTaskFlag(c *gin.Context) {
	userId, _ := strconv.Atoi(c.Param("userId"))
	taskId, _ := strconv.Atoi(c.Param("taskId"))

	var (
		request struct {
			Flag domain.Process `form:"flag"`
		}
		err error
	)

	if err = c.Bind(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Errorf("не удалось обновить статус задачи: %s", err),
		})
		return
	}

	if err = h.task.Update(&taskId, &userId, nil, nil, &request.Flag); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Errorf("не удалось обновить статус задачи: %s", err),
		})
		return
	}

	c.Redirect(http.StatusSeeOther, "/")
}
