package exceptions

// ApiException represents a custom application error
// Equivalent to .NET ApiException
type ApiException struct {
	Message string
}

func (e *ApiException) Error() string {
	return e.Message
}

func NewApiException(message string) *ApiException {
	return &ApiException{Message: message}
}

// ValidationException represents validation errors
// Equivalent to .NET ValidationException
type ValidationException struct {
	Message string
	Errors  []string
}

func (e *ValidationException) Error() string {
	return e.Message
}

func NewValidationException(message string, errors ...string) *ValidationException {
	return &ValidationException{
		Message: message,
		Errors:  errors,
	}
}

// NotFoundException represents resource not found errors
// Equivalent to .NET NotFoundException
type NotFoundException struct {
	Message string
}

func (e *NotFoundException) Error() string {
	return e.Message
}

func NewNotFoundException(message string) *NotFoundException {
	return &NotFoundException{Message: message}
}

// UnauthorizedException represents authorization errors
// Equivalent to .NET UnauthorizedException
type UnauthorizedException struct {
	Message string
}

func (e *UnauthorizedException) Error() string {
	return e.Message
}

func NewUnauthorizedException(message string) *UnauthorizedException {
	return &UnauthorizedException{Message: message}
}

// ExternalApiException represents external API errors
// Equivalent to .NET ExternalApiException
type ExternalApiException struct {
	Message string
}

func (e *ExternalApiException) Error() string {
	return e.Message
}

func NewExternalApiException(message string) *ExternalApiException {
	return &ExternalApiException{Message: message}
}

// NullFileException represents null file errors
// Equivalent to .NET NullFileException
type NullFileException struct {
	Message string
}

func (e *NullFileException) Error() string {
	return e.Message
}

func NewNullFileException(message string) *NullFileException {
	return &NullFileException{Message: message}
}

// RecordAlreadyExistException represents duplicate record errors
// Equivalent to .NET RecordAlreadyExistException
type RecordAlreadyExistException struct {
	Message string
}

func (e *RecordAlreadyExistException) Error() string {
	return e.Message
}

func NewRecordAlreadyExistException(message string) *RecordAlreadyExistException {
	return &RecordAlreadyExistException{Message: message}
}