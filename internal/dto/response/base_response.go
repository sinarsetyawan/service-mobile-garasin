package response

type BaseResponse[T any] struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
}

func Success[T any](message string, data T) BaseResponse[T] {
	return BaseResponse[T]{Status: true, Message: message, Data: data}
}

func SuccessNoData(message string) BaseResponse[any] {
	return BaseResponse[any]{Status: true, Message: message}
}

func Error(message string, errDetail string) BaseResponse[any] {
	msg := message
	if errDetail != "" {
		msg = errDetail
	}
	return BaseResponse[any]{Status: false, Message: msg}
}

func ErrorOnly(message string) BaseResponse[any] {
	return BaseResponse[any]{Status: false, Message: message}
}
