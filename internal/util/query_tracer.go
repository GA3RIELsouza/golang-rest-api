package util

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

type ZapQueryTracer struct {
	Logger *zap.Logger
}

type ctxKey string

const (
	sqlKey   ctxKey = "sql"
	startKey ctxKey = "startTime"
)

func (t ZapQueryTracer) TraceQueryStart(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	ctx = context.WithValue(ctx, sqlKey, data.SQL)
	ctx = context.WithValue(ctx, startKey, time.Now())

	t.Logger.Info("Query started", zap.String("sql", data.SQL))
	return ctx
}

func (t ZapQueryTracer) TraceQueryEnd(ctx context.Context, conn *pgx.Conn, data pgx.TraceQueryEndData) {
	sql, _ := ctx.Value(sqlKey).(string)
	start, _ := ctx.Value(startKey).(time.Time)
	duration := time.Since(start)

	t.Logger.Info("Query finished",
		zap.String("sql", sql),
		zap.String("commandTag", data.CommandTag.String()),
		zap.Duration("latency", duration),
		zap.Error(data.Err),
	)
}
