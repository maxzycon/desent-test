package sequence

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/maxzycon/desent-test/internal/config"
	"github.com/maxzycon/desent-test/pkg/util/timeutil"
	"github.com/redis/go-redis/v9"
)

type ResetType int

const (
	ResetNone ResetType = iota
	ResetDaily
	ResetMonthly
	ResetYearly
)

type SequenceConfig struct {
	Code     string
	Template string
	Padding  int
	Reset    ResetType
	Expiry   *time.Duration // how long the key stays → EX: 24*time.Hour
}

type Generator struct {
	rdb *redis.Client
}

func NewGenerator(rdb *redis.Client) *Generator {
	return &Generator{rdb: rdb}
}

// build redis key including date parts
func buildKey(code string, reset ResetType) string {
	now := time.Now()
	conf := config.Get()

	switch reset {
	case ResetDaily:
		return fmt.Sprintf("seq_%s:%s:%04d%02d%02d",
			conf.AppEnv, code, now.Year(), now.Month(), now.Day())
	case ResetMonthly:
		return fmt.Sprintf("seq_%s:%s:%04d%02d", conf.AppEnv, code, now.Year(), now.Month())
	case ResetYearly:
		return fmt.Sprintf("seq_%s:%s:%04d", conf.AppEnv, code, now.Year())
	default:
		return fmt.Sprintf("seq_%s:%s", conf.AppEnv, code)
	}
}

// Replace dynamic placeholders in template
func replacePlaceholders(template string, number string) string {
	now := timeutil.ConvertLocalTime(time.Now())

	// Basic placeholders
	result := strings.ReplaceAll(template, "{number}", number)
	result = strings.ReplaceAll(result, "{year}", fmt.Sprintf("%04d", now.Year()))
	result = strings.ReplaceAll(result, "{month}", fmt.Sprintf("%02d", now.Month()))
	result = strings.ReplaceAll(result, "{day}", fmt.Sprintf("%02d", now.Day()))
	result = strings.ReplaceAll(result, "{date}", now.Format("2006-01-02"))

	// Regex: {date:YYYYMMDD} or {date:YY-MM}
	reDate := regexp.MustCompile(`\{date:([A-Za-z0-9\-\/]+)\}`)
	matches := reDate.FindAllStringSubmatch(result, -1)

	for _, m := range matches {
		fullTag := m[0]
		format := m[1]

		// convert format (YYYY → 2006, MM → 01, DD → 02)
		goFormat := format
		goFormat = strings.ReplaceAll(goFormat, "YYYY", "2006")
		goFormat = strings.ReplaceAll(goFormat, "YY", "06")
		goFormat = strings.ReplaceAll(goFormat, "MM", "01")
		goFormat = strings.ReplaceAll(goFormat, "DD", "02")

		formatted := now.Format(goFormat)
		result = strings.Replace(result, fullTag, formatted, 1)
	}
	return result
}

func (g *Generator) Next(ctx context.Context, cfg SequenceConfig) (string, error) {
	key := buildKey(cfg.Code, cfg.Reset)

	// atomic redis increment
	num, err := g.rdb.Incr(ctx, key).Result()
	if err != nil {
		return "", err
	}

	// Set expiration ONLY if key is new (NX = only if not exist)
	if cfg.Expiry != nil && *cfg.Expiry > 0 {
		g.rdb.ExpireNX(ctx, key, *cfg.Expiry)
	}

	// padded sequence number
	numStr := fmt.Sprintf("%0*d", cfg.Padding, num)

	// dynamic placeholder replacement
	final := replacePlaceholders(cfg.Template, numStr)

	return final, nil
}
