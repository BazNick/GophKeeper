// Package ui предоставляет интерфейс командной строки для клиента GophKeeper.
// Реализует все пользовательские команды с использованием фреймворка Cobra CLI.
package ui

import (
	"fmt"

	"github.com/spf13/cobra"

	"gophkeeper/internal/client/config"
)

var (
	cfg *config.Config
	buildVersion = "dev"
	buildDate = "unknown"
)

var rootCmd = &cobra.Command{
	Use:   "gophkeeper",
	Short: "GophKeeper - Безопасное управление паролями и данными",
	Long: `GophKeeper - это безопасная клиент-серверная система для хранения:
  - Учетных данных логин/пароль
  - Текстовых заметок
  - Бинарных файлов
  - Информации о банковских картах

Все данные зашифрованы и синхронизированы между вашими устройствами.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Показать информацию о версии",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Клиент GophKeeper\n")
			fmt.Printf("Версия: %s\n", buildVersion)
			fmt.Printf("Дата сборки: %s\n", buildDate)
		},
	})
}

// initConfig загружает конфигурацию
func initConfig() {
	var err error
	cfg, err = config.Load()
	if err != nil {
		fmt.Printf("Предупреждение: Не удалось загрузить конфигурацию: %v\n", err)
		cfg = &config.Config{
			ServerAddress: "localhost:50051",
		}
	}
}

// GetConfig возвращает текущую конфигурацию
func GetConfig() *config.Config {
	return cfg
}

// SetVersion устанавливает версию сборки (вызывается из main)
func SetVersion(version, date string) {
	buildVersion = version
	buildDate = date
}
