package models

type User struct {
	ID       string `bson:"_id,omitempty" json:"id"`
	Username string `bson:"username" json:"username" binding:"required"`
	Email    string `bson:"email" json:"email" binding:"required"`
	Password string `bson:"password" json:"password" binding:"required"`
	City     string `bson:"city" json:"city" binding:"required"`
}
type UserStats struct {
	City  string `bson:"_id" json:"city"`
	Count int    `bson:"count" json:"count"`
}
