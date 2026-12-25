package models

type Identity struct{ ID, Role string }
type User struct {
	Identity
	Hash string
}
