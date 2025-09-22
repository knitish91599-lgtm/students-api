package types

type Students struct {
	Id    int64  //`validate:"required"`
	Name  string `validate:"required"`
	Email string `validate:"required"`
	Age   int    `validate:"required"`
}
