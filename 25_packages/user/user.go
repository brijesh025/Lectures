package user

type User struct {
	Email string // even the variables inside the struct should be capitalized to make them public and accessible from other packages
	Name string
}