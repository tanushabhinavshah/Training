package models

type User struct {
	ID			int		`json:"id"`
	Name		string	`json:"name"`
	Email		string	`json:"email"`
	Role		string	`json:"role"`
}

type UserStore struct {
	Users map[int]User
	NextID int
}

func NewUserStore() *UserStore {
	return &UserStore{
		Users: make(map[int]User),
		NextID: 1,
	}
}