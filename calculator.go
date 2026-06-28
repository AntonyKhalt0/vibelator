package main

import (
	"strconv"
	"strings"
	"unicode"
)

// Calculator — структура калькулятора
type Calculator struct{}

// CalculateRequest — запрос с математическим выражением
type CalculateRequest struct {
	Expression string `json:"expression" binding:"required"`
}

// CalculateResponse — ответ с результатом вычисления
type CalculateResponse struct {
	Expression string  `json:"expression"`
	Result     float64 `json:"result"`
}

// NewCalculator — создание нового калькулятора
func NewCalculator() *Calculator {
	return &Calculator{}
}

// Calculate — вычисление математического выражения
func (c *Calculator) Calculate(expr string) (float64, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, &Error{Message: "empty expression"}
	}

	tokens, err := c.tokenize(expr)
	if err != nil {
		return 0, err
	}

	return c.evaluate(tokens)
}

// tokenize — разбор выражения на токены (числа и операторы)
func (c *Calculator) tokenize(expr string) ([]interface{}, error) {
	var tokens []interface{}
	i := 0

	for i < len(expr) {
		// Пропуск пробелов
		if unicode.IsSpace(rune(expr[i])) {
			i++
			continue
		}

		// Число (включая десятичные и отрицательные)
		if unicode.IsDigit(rune(expr[i])) || expr[i] == '.' || (expr[i] == '-' && (len(tokens) == 0 || isOperator(tokens[len(tokens)-1]))) {
			start := i
			if expr[i] == '-' {
				i++
			}
			for i < len(expr) && (unicode.IsDigit(rune(expr[i])) || expr[i] == '.') {
				i++
			}
			numStr := expr[start:i]
			num, err := strconv.ParseFloat(numStr, 64)
			if err != nil {
				return nil, &Error{Message: "invalid number: " + numStr}
			}
			tokens = append(tokens, num)
			continue
		}

		// Операторы
		switch expr[i] {
		case '+', '-', '*', '/':
			tokens = append(tokens, string(expr[i]))
			i++
		default:
			return nil, &Error{Message: "invalid character: '" + string(expr[i]) + "'"}
		}
	}

	return tokens, nil
}

// isOperator — проверка, является ли токен оператором
func isOperator(token interface{}) bool {
	if op, ok := token.(string); ok {
		return len(op) == 1 && (op[0] == '+' || op[0] == '-' || op[0] == '*' || op[0] == '/')
	}
	return false
}

// evaluate — вычисление токенов с учетом приоритета операторов
func (c *Calculator) evaluate(tokens []interface{}) (float64, error) {
	if len(tokens) == 0 {
		return 0, &Error{Message: "empty expression"}
	}

	// Обработка унарного минуса в начале выражения
	if len(tokens) > 0 {
		if op, ok := tokens[0].(string); ok && len(op) == 1 && op[0] == '-' {
			if num, ok := tokens[1].(float64); ok {
				tokens[1] = -num
				tokens = append(tokens[:0], tokens[1:]...)
			}
		}
	}

	// Обработка умножения и деления (высший приоритет)
	for {
		hasMD := false
		for i := 0; i < len(tokens)-1; i++ {
			if op, ok := tokens[i].(string); ok && len(op) == 1 && (op[0] == '*' || op[0] == '/') {
				prev := tokens[i-1].(float64)
				next := tokens[i+1].(float64)
				var result float64
				if op[0] == '*' {
					result = prev * next
				} else {
					if next == 0 {
						return 0, &Error{Message: "division by zero"}
					}
					result = prev / next
				}
				tokens = append(tokens[:i-1], append([]interface{}{result}, tokens[i+2:]...)...)
				hasMD = true
				break
			}
		}
		if !hasMD {
			break
		}
	}

	// Обработка сложения и вычитания (низший приоритет)
	for {
		if len(tokens) == 1 {
			return tokens[0].(float64), nil
		}
		if len(tokens) < 3 {
			break
		}
		op := tokens[1].(string)
		if len(op) != 1 || (op[0] != '+' && op[0] != '-') {
			break
		}
		prev := tokens[0].(float64)
		next := tokens[2].(float64)
		var result float64
		if op[0] == '+' {
			result = prev + next
		} else {
			result = prev - next
		}
		tokens = append([]interface{}{result}, tokens[3:]...)
	}

	return tokens[0].(float64), nil
}

// Error — пользовательская ошибка
type Error struct {
	Message string
}

func (e *Error) Error() string {
	return e.Message
}
