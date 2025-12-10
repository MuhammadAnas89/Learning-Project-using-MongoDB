package models

type Order struct {
	ID          string  `bson:"_id,omitempty" json:"id"`
	UserID      string  `bson:"user_id" json:"user_id" binding:"required"`
	ProductName string  `bson:"product_name" json:"product_name" binding:"required"`
	Amount      float64 `bson:"amount" json:"amount" binding:"required"`
}

type UserSpending struct {
	UserName   string  `bson:"_id" json:"username"`
	TotalOrder int     `bson:"total_orders" json:"total_orders"`
	TotalSpent float64 `bson:"total_spent" json:"total_spent"`
}
