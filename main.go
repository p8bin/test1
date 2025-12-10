package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"
)

func main() {

	fmt.Printf(time.Now().Format("2006-01-02"))

	slog.SetLogLoggerLevel(slog.LevelDebug)

	slog.Debug("hello, world") //   ///
	slog.Info("hello, world")  //   ///

	slog.Warn("hello, world")

	slog.Error("hello, world")

	func() {
		logger := slog.New(slog.NewTextHandler(os.Stdout, nil)).WithGroup("func1")
		logger.Info("hello, world", "user", os.Getenv("USER"))
	}()

	func() {
		logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("withsome")
		logger.Info("hello, world", "user", os.Getenv("USER"))
	}()

	slog.Log(nil, 2, "hello, world", slog.String("k2", "some string value"))

}
