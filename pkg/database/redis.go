package database

import (
	"context"

	"github.com/maxzycon/desent-test/internal/config"
	"github.com/maxzycon/desent-test/pkg/util/ratelimit"
	"github.com/maxzycon/desent-test/pkg/util/sequence"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
)

type InitRedisParams struct {
	Conf *config.RedisConfig
}

var (
	rdb               *redis.Client
	rateLimiter       *ratelimit.RateLimiter
	sequenceGenerator *sequence.Generator
)

func InitRedis(r *InitRedisParams) {
	// Redis options
	db := redis.NewClient(&redis.Options{
		Addr:     r.Conf.Address,
		Username: r.Conf.Username,
		Password: r.Conf.Password, // no password set
		DB:       0,               // use default DB
	})
	result, err := db.Ping(context.Background()).Result()
	if err != nil {
		logrus.Errorf("err ping redis %v", err)
		return
	}
	logrus.Info("-------- success redis")
	logrus.Info(result)
	rdb = db

	// ----- Redis limiter
	limiter := ratelimit.NewRateLimiter(db)
	rateLimiter = limiter

	// ----- Sequence
	sequenceGenerator = sequence.NewGenerator(rdb)
	// ----- Sync System Config
	// err = SyncSystemConfig()
	// if err != nil {
	// 	panic(err)
	// }
}

//	func SyncSystemConfig() (err error) {
//		script := redis.NewScript(`
//	        local key = KEYS[1]
//	        local newValue = tonumber(ARGV[1])
//
//	        local current = redis.call("GET", key)
//	        if not current then
//	            redis.call("SET", key, newValue)
//	            return newValue
//	        end
//
//	        current = tonumber(current)
//
//	        if newValue > current then
//	            redis.call("SET", key, newValue)
//	            return newValue
//	        end
//
//	        return current
//	    `)
//
//		conf := config.Get()
//		db := GetGormDB()
//		if err = db.Transaction(func(tx *gorm.DB) error {
//			var configInvoice, configClaim, configOrderNo struct {
//				ID           int `gorm:"column:id"`
//				NilaiString1 int `gorm:"column:nilaiString1"`
//			}
//
//			if err := tx.
//				Clauses(clause.Locking{Strength: "UPDATE"}).
//				Select("id, prefix, nilaiString1").
//				Table("system_config").
//				Where("fcompanyBean = 4 AND kode1 = 'URUT_INV_JUAL_'").
//				First(&configInvoice).Error; err != nil {
//				tx.Rollback()
//				return fmt.Errorf("failed to get invoice config: %w", err)
//			}
//
//			if err := tx.
//				Clauses(clause.Locking{Strength: "UPDATE"}).
//				Select("id, prefix, nilaiString1").
//				Table("system_config").
//				Where("fcompanyBean = 4 AND kode1 = 'URUT_ORDER_JUAL_'").
//				First(&configOrderNo).Error; err != nil {
//				tx.Rollback()
//				return fmt.Errorf("failed to get order no config: %w", err)
//			}
//
//			if err := tx.
//				Clauses(clause.Locking{Strength: "UPDATE"}).
//				Select("id, prefix, nilaiString1").
//				Table("system_config").
//				Where("fcompanyBean = 4 AND kode1 = 'URUT_CLAIM'").
//				First(&configClaim).Error; err != nil {
//				tx.Rollback()
//				return fmt.Errorf("failed to get claim config: %w", err)
//			}
//
//			invoiceKey := fmt.Sprintf("seq_%s:%s", conf.AppEnv, consts.RedisIncrementInvoiceNo)
//			orderNoKey := fmt.Sprintf("seq_%s:%s", conf.AppEnv, consts.RedisIncrementOrderNo)
//			claimKey := fmt.Sprintf("seq_%s:%s", conf.AppEnv, consts.RedisIncrementClaim)
//
//			ctxTimeout, cancel := context.WithTimeout(context.Background(), 30*time.Second)
//
//			defer cancel()
//
//			_, err := script.Run(ctxTimeout, rdb, []string{invoiceKey}, configInvoice.NilaiString1).Result()
//			if err != nil {
//				return err
//			}
//
//			_, err = script.Run(ctxTimeout, rdb, []string{orderNoKey}, configOrderNo.NilaiString1).Result()
//			if err != nil {
//				return err
//			}
//
//			_, err = script.Run(ctxTimeout, rdb, []string{claimKey}, configClaim.NilaiString1).Result()
//			if err != nil {
//				return err
//			}
//
//			return nil
//		}); err != nil {
//			return err
//		}
//		return nil
//	}
func GetRdb() *redis.Client {
	return rdb
}

func GetRdbRateLimiter() *ratelimit.RateLimiter {
	return rateLimiter
}

func GetRdbSequence() *sequence.Generator {
	return sequenceGenerator
}
