package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"gophkeeper/internal/client/api"
	"gophkeeper/pkg/proto"
)

// syncCmd представляет команду синхронизации
var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Синхронизировать данные с сервером",
	Long: `Синхронизирует ваши локальные данные с сервером GophKeeper.
Это обеспечивает наличие последних данных на всех ваших устройствах.`,
	RunE: runSync,
}

func init() {
	rootCmd.AddCommand(syncCmd)
}

func runSync(cmd *cobra.Command, args []string) error {
	if !cfg.IsAuthenticated() {
		return fmt.Errorf("not authenticated. Please run 'gophkeeper login' first")
	}

	fmt.Println("Синхронизация с сервером...")

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()
	client.SetToken(cfg.Token)

	lastSyncTime := time.Time{}

	var localItems []*proto.DataItem

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	serverItems, syncTime, conflicts, err := client.SyncData(ctx, lastSyncTime, localItems)
	if err != nil {
		return fmt.Errorf("ошибка синхронизации: %w", err)
	}

	fmt.Printf("✓ Синхронизация завершена в %s\n", syncTime.Format(time.RFC3339))
	fmt.Printf("  Элементов на сервере: %d\n", len(serverItems))

	if len(conflicts) > 0 {
		fmt.Printf("  ⚠ Обнаружены конфликты: %d\n", len(conflicts))
		fmt.Println("  ID конфликтующих элементов:")
		for _, id := range conflicts {
			fmt.Printf("    - %s\n", id)
		}
		fmt.Println("  Разрешите конфликты вручную используя команду 'gophkeeper get'")
	}

	return nil
}
