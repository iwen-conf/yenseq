package workflow

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func EvaluateRoute(expression string, ctxVars map[string]any) (bool, error) {
	expr := strings.TrimSpace(expression)
	if expr == "" {
		return false, errors.New("empty route expression")
	}
	if expr == "default" {
		return true, nil
	}
	parts := strings.Fields(expr)
	if len(parts) != 3 {
		return false, fmt.Errorf("unsupported route expression: %s", expr)
	}
	left, op, right := parts[0], parts[1], parts[2]
	if !strings.HasPrefix(left, "context.") {
		return false, fmt.Errorf("unsupported route lhs: %s", left)
	}
	field := strings.TrimPrefix(left, "context.")
	value, ok := ctxVars[field]
	if !ok {
		return false, nil
	}
	switch op {
	case ">":
		leftNumber, ok := toFloat64(value)
		if !ok {
			return false, fmt.Errorf("route value is not numeric: %s", field)
		}
		rightNumber, err := strconv.ParseFloat(right, 64)
		if err != nil {
			return false, err
		}
		return leftNumber > rightNumber, nil
	case "<":
		leftNumber, ok := toFloat64(value)
		if !ok {
			return false, fmt.Errorf("route value is not numeric: %s", field)
		}
		rightNumber, err := strconv.ParseFloat(right, 64)
		if err != nil {
			return false, err
		}
		return leftNumber < rightNumber, nil
	case "==":
		if leftNumber, ok := toFloat64(value); ok {
			rightNumber, err := strconv.ParseFloat(right, 64)
			if err == nil {
				return leftNumber == rightNumber, nil
			}
		}
		return stringifyValue(value) == trimLiteral(right), nil
	case "!=":
		if leftNumber, ok := toFloat64(value); ok {
			rightNumber, err := strconv.ParseFloat(right, 64)
			if err == nil {
				return leftNumber != rightNumber, nil
			}
		}
		return stringifyValue(value) != trimLiteral(right), nil
	case "in":
		if raw := trimLiteral(right); raw != "" {
			items := strings.Split(raw, ",")
			needle := stringifyValue(value)
			for idx := range items {
				items[idx] = strings.TrimSpace(items[idx])
			}
			return slices.Contains(items, needle), nil
		}
		return false, nil
	default:
		return false, fmt.Errorf("unsupported route operator: %s", op)
	}
}

func toFloat64(value any) (float64, bool) {
	switch v := value.(type) {
	case int:
		return float64(v), true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case float32:
		return float64(v), true
	case float64:
		return v, true
	default:
		return 0, false
	}
}

func stringifyValue(value any) string {
	return trimLiteral(fmt.Sprintf("%v", value))
}

func trimLiteral(raw string) string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	return strings.Trim(raw, `"'`)
}
