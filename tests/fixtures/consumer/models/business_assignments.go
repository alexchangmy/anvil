package models

import "github.com/alexchangmy/anvil/database/orm"

// CurrentEmailAssignment supplies the user's email, including an explicit empty string.
// Example: orm.Insert(ctx, db, Users.Table, user.CurrentEmailAssignment()).
func (u User) CurrentEmailAssignment() orm.Assignment[User] {
	return orm.Set(Users.Email, u.Email)
}
