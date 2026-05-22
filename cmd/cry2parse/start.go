package main

import (
	"context"
	"os"

	"cry2parse/internal/app"
	"github.com/spf13/cobra"
)

func init() {
	var cfg app.Cfg

	cmd := &cobra.Command{
		Use:   "start",
		Short: "запустить парсер",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg.Stderr = os.Stderr
			return app.Run(context.Background(), cfg)
		},
	}

	cmd.Flags().StringVar(&cfg.Model, "model", "", "слаг модели (например: iongem)")
	cmd.Flags().StringVar(&cfg.Background, "background", "", "фильтр по фону (точное совпадение)")
	cmd.Flags().BoolVar(&cfg.Full, "full", false, "включить данные о дарителе")
	cmd.Flags().StringVar(&cfg.Output, "output", "", "путь к файлу (по умолчанию: <модель>_<дата>.json)")

	root.AddCommand(cmd)
}
