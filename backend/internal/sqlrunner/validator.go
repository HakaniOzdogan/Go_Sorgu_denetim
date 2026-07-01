package sqlrunner

import (
	"fmt"
	"regexp"
	"strings"
)

// allowedTables, SQL Runner üzerinden erişilebilecek tabloların whitelist'i.
// "users" ve "audit_log" bilerek dışarıda bırakıldı: şifre hash'i ve denetim
// kayıtları gibi hassas veriler serbest SQL denemeleriyle okunmamalı/değiştirilmemeli.
var allowedTables = map[string]bool{
	"products": true,
	"orders":   true,
}

// dangerousKeywords, whitelist'e giren bir sorgunun içinde bile bulunmaması
// gereken kelimeler. Basit bir regex tabanlı kontrol olduğu için mükemmel bir
// SQL parser değildir, ama öğrenim projesinin tehdit modeli için yeterlidir.
var dangerousKeywords = []string{
	"DROP", "TRUNCATE", "ALTER", "GRANT", "REVOKE", "CREATE",
	"COPY", "VACUUM", "EXECUTE", "CALL", "DO", "ATTACH",
}

var (
	fromTablePattern   = regexp.MustCompile(`(?i)\bFROM\s+([a-zA-Z_][a-zA-Z0-9_]*)`)
	intoTablePattern   = regexp.MustCompile(`(?i)\bINTO\s+([a-zA-Z_][a-zA-Z0-9_]*)`)
	updateTablePattern = regexp.MustCompile(`(?i)\bUPDATE\s+([a-zA-Z_][a-zA-Z0-9_]*)`)
	wordPattern        = regexp.MustCompile(`[a-zA-Z_][a-zA-Z0-9_]*`)
)

// ValidatedQuery, güvenlik kontrollerinden geçmiş bir sorgu hakkındaki bilgidir.
type ValidatedQuery struct {
	Operation string // SELECT / INSERT / UPDATE / DELETE
	TableName string
}

// Validate, kullanıcının SQL Runner'a gönderdiği sorguyu kontrol eder.
// Sorgu güvenli bulunmazsa (yasak komut, whitelist dışı tablo, çoklu statement,
// role'ün izin vermediği bir işlem) açıklayıcı bir hata döner.
func Validate(rawQuery string, role string) (ValidatedQuery, error) {
	query := strings.TrimSpace(rawQuery)
	if query == "" {
		return ValidatedQuery{}, fmt.Errorf("sorgu boş olamaz")
	}

	if err := ensureSingleStatement(query); err != nil {
		return ValidatedQuery{}, err
	}

	upper := strings.ToUpper(query)
	for _, word := range wordPattern.FindAllString(upper, -1) {
		for _, keyword := range dangerousKeywords {
			if word == keyword {
				return ValidatedQuery{}, fmt.Errorf("izin verilmeyen komut: %s", keyword)
			}
		}
	}

	operation, err := detectOperation(upper)
	if err != nil {
		return ValidatedQuery{}, err
	}

	if role == "viewer" && operation != "SELECT" {
		return ValidatedQuery{}, fmt.Errorf("viewer rolü sadece SELECT çalıştırabilir")
	}

	tableName, err := detectTable(query, operation)
	if err != nil {
		return ValidatedQuery{}, err
	}

	if !allowedTables[strings.ToLower(tableName)] {
		return ValidatedQuery{}, fmt.Errorf("'%s' tablosuna SQL Runner üzerinden erişim izni yok", tableName)
	}

	return ValidatedQuery{Operation: operation, TableName: tableName}, nil
}

// ensureSingleStatement, kullanıcının ";" ile birden fazla sorguyu art arda
// çalıştırmasını engeller (stacked queries koruması).
func ensureSingleStatement(query string) error {
	trimmed := strings.TrimSuffix(strings.TrimSpace(query), ";")
	if strings.Contains(trimmed, ";") {
		return fmt.Errorf("tek seferde sadece bir SQL komutu çalıştırabilirsiniz")
	}
	if strings.Contains(query, "--") || strings.Contains(query, "/*") {
		return fmt.Errorf("sorgu içinde yorum (comment) kullanımına izin verilmiyor")
	}
	return nil
}

func detectOperation(upperQuery string) (string, error) {
	switch {
	case strings.HasPrefix(upperQuery, "SELECT"):
		return "SELECT", nil
	case strings.HasPrefix(upperQuery, "INSERT"):
		return "INSERT", nil
	case strings.HasPrefix(upperQuery, "UPDATE"):
		return "UPDATE", nil
	case strings.HasPrefix(upperQuery, "DELETE"):
		return "DELETE", nil
	default:
		return "", fmt.Errorf("sadece SELECT, INSERT, UPDATE, DELETE komutlarına izin veriliyor")
	}
}

func detectTable(query, operation string) (string, error) {
	var pattern *regexp.Regexp
	switch operation {
	case "SELECT", "DELETE":
		pattern = fromTablePattern
	case "INSERT":
		pattern = intoTablePattern
	case "UPDATE":
		pattern = updateTablePattern
	}

	match := pattern.FindStringSubmatch(query)
	if match == nil {
		return "", fmt.Errorf("sorgudaki tablo adı tespit edilemedi")
	}
	return match[1], nil
}
