package domain

type User struct {
	Id       int
	Email    string
	Name     string
	Password string
	IconPath string
	Token    string
}

type Task struct {
	Id          int
	UserId      int
	TaskName    string
	Description string
	Flag        Process
}

type UserData struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	IconPath string `json:"icon_path"`
	UserId   int    `json:"user_id"`
}

type Process int

const (
	NotDone Process = 1 + iota
	InProgress
	Done
)
