package entity

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"nome"`
	Email string `json:"email"`
}

func NewUser() *User {
	return &User{}
}
