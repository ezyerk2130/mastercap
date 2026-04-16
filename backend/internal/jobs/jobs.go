package jobs

import (
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/mastercap/backend/config"
)

// Job type constants
const (
	TypeOCRProcess         = "ocr:process"
	TypePDFGenerate        = "pdf:generate"
	TypeGePGPoll           = "gepg:poll"
	TypeBRELASync          = "brela:sync"
	TypeComplianceAlert    = "compliance:alert"
	TypeWhatsAppSend       = "whatsapp:send"
	TypeExchangeRateRefresh = "exchange_rate:refresh"
)

// RegisterHandlers registers all job handlers with the Asynq mux.
func RegisterHandlers(mux *asynq.ServeMux, pool *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) {
	mux.HandleFunc(TypeOCRProcess, NewOCRProcessor(pool, cfg).Handle)
	mux.HandleFunc(TypePDFGenerate, NewPDFGenerator(pool, cfg).Handle)
	mux.HandleFunc(TypeGePGPoll, NewGePGPoller(pool, cfg).Handle)
	mux.HandleFunc(TypeBRELASync, NewBRELASyncer(pool, cfg).Handle)
	mux.HandleFunc(TypeComplianceAlert, NewComplianceAlerter(pool, rdb, cfg).Handle)
	mux.HandleFunc(TypeWhatsAppSend, NewWhatsAppSender(cfg).Handle)
	mux.HandleFunc(TypeExchangeRateRefresh, NewExchangeRateRefresher(rdb, cfg).Handle)
}

// RegisterSchedules registers periodic job schedules.
func RegisterSchedules(scheduler *asynq.Scheduler) {
	// GePG payment status polling — every 5 minutes
	scheduler.Register("*/5 * * * *", asynq.NewTask(TypeGePGPoll, nil))

	// BRELA ORS sync — every night at 2am EAT
	scheduler.Register("0 2 * * *", asynq.NewTask(TypeBRELASync, nil))

	// Compliance alerts — every morning at 8am EAT
	scheduler.Register("0 8 * * *", asynq.NewTask(TypeComplianceAlert, nil))

	// Exchange rate refresh — every day at 6am EAT
	scheduler.Register("0 6 * * *", asynq.NewTask(TypeExchangeRateRefresh, nil))
}
