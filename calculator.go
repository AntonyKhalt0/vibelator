package main

// Calculator — структура калькулятора
type Calculator struct{}

// OperationRequest — запрос с операцией
type OperationRequest struct {
	Operand1 float64 `json:"operand1" binding:"required"`
	Operand2 float64 `json:"operand2" binding:"required"`
}

// OperationResponse — ответ с результатом
type OperationResponse struct {
	Operand1  float64 `json:"operand1"`
	Operand2  float64 `json:"operand2"`
	Operator  string  `json:"operator"`
	Result    float64 `json:"result"`
	Operation string  `json:"operation"`
}

// NewCalculator — создание нового калькулятора
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Add — сложение двух чисел
func (c *Calculator) Add(a, b float64) float64 {
	return a + b
}

// Subtract — вычитание двух чисел
func (c *Calculator) Subtract(a, b float64) float64 {
	return a - b
}

// Multiply — умножение двух чисел
func (c *Calculator) Multiply(a, b float64) float64 {
	return a * b
}

// Divide — деление двух чисел
func (c *Calculator) Divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, &Error{Message: "division by zero"}
	}
	return a / b, nil
}

// Error — пользовательская ошибка
type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}
