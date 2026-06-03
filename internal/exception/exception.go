package exception

type BusinessException struct {
	Message string
}

func (e *BusinessException) Error() string {
	return e.Message
}

func NewBusinessException(msg string) *BusinessException {
	return &BusinessException{Message: msg}
}

type ResourceNotFoundException struct {
	Message string
}

func (e *ResourceNotFoundException) Error() string {
	return e.Message
}

func NewResourceNotFoundException(msg string) *ResourceNotFoundException {
	return &ResourceNotFoundException{Message: msg}
}
