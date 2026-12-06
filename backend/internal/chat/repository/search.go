package repository

import "strings"

// Превращает текст запроса в шаблон ILIKE «содержит»: '%текст%'.
// Знаки % и _ в запросе ищутся как обычные символы, а не как подстановки.
// Пустой запрос — пустой шаблон: в List это значит «без поиска».
func containsPattern(q string) string {
	if q == "" {
		return ""
	}

	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	return "%" + escaped + "%"
}
