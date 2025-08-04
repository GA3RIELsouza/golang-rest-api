package model

type Response struct {
	Message string `json:"message"`
}

var (
	NullIdResponse = Response{
		Message: "Id cannot be null",
	}
	NotIntegerIdResponse = Response{
		Message: "Id must be 32 bits integer",
	}
	EntityNotFoundResponse = Response{
		Message: "Entity could not be found",
	}
)
