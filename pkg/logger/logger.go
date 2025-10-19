package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
}

type LogrusLogger struct {
	logger *logrus.Logger
}

func New() *LogrusLogger {
	log := logrus.New()
	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	log.SetLevel(logrus.InfoLevel)

	return &LogrusLogger{logger: log}
}

func (l *LogrusLogger) Info(msg string, fields ...interface{}) {
	l.logger.WithFields(l.toFields(fields...)).Info(msg)
}

func (l *LogrusLogger) Error(msg string, fields ...interface{}) {
	l.logger.WithFields(l.toFields(fields...)).Error(msg)
}

func (l *LogrusLogger) Warn(msg string, fields ...interface{}) {
	l.logger.WithFields(l.toFields(fields...)).Warn(msg)
}

func (l *LogrusLogger) Debug(msg string, fields ...interface{}) {
	l.logger.WithFields(l.toFields(fields...)).Debug(msg)
}

func (l *LogrusLogger) toFields(fields ...interface{}) logrus.Fields {
	if len(fields) == 0 {
		return nil
	}

	result := make(logrus.Fields)
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			if key, ok := fields[i].(string); ok {
				result[key] = fields[i+1]
			}
		}
	}
	return result
}
