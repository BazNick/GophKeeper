package ui

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh/terminal"

	"gophkeeper/internal/client/api"
	"gophkeeper/pkg/proto"
)

// addCmd представляет команду добавления
var addCmd = &cobra.Command{
	Use:   "add [тип]",
	Short: "Добавить новый элемент данных",
	Long: `Добавить новый элемент данных в GophKeeper.

Доступные типы:
  - credentials: Пары логин/пароль
  - text: Произвольные текстовые заметки
  - binary: Бинарные файлы
  - card: Информация о банковских картах`,
	Args: cobra.ExactArgs(1),
	RunE: runAdd,
}

// listCmd представляет команду списка
var listCmd = &cobra.Command{
	Use:   "list [тип]",
	Short: "Показать все элементы данных",
	Long:  `Показать все элементы данных указанного типа, или все элементы если тип не указан.`,
	RunE:  runList,
}

// getCmd представляет команду получения
var getCmd = &cobra.Command{
	Use:   "get [id]",
	Short: "Получить конкретный элемент данных",
	Long:  `Получить и отобразить конкретный элемент данных по его ID.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runGet,
}

// deleteCmd представляет команду удаления
var deleteCmd = &cobra.Command{
	Use:   "delete [id]",
	Short: "Удалить элемент данных",
	Long:  `Удалить элемент данных по его ID.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runDelete,
}

func init() {
	rootCmd.AddCommand(addCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(getCmd)
	rootCmd.AddCommand(deleteCmd)
}

func runAdd(cmd *cobra.Command, args []string) error {
	if !cfg.IsAuthenticated() {
		return fmt.Errorf("not authenticated. Please run 'gophkeeper login' first")
	}

	itemType := strings.ToLower(args[0])

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Название: ")
	name, _ := reader.ReadString('\n')
	name = strings.TrimSpace(name)

	fmt.Print("Метаданные (опционально): ")
	metadata, _ := reader.ReadString('\n')
	metadata = strings.TrimSpace(metadata)

	var item *proto.DataItem

	switch itemType {
	case "credentials":
		item = addCredentials(reader, name, metadata)
	case "text":
		item = addText(reader, name, metadata)
	case "card":
		item = addCard(reader, name, metadata)
	default:
		return fmt.Errorf("неверный тип. Используйте: credentials, text, или card")
	}

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()
	client.SetToken(cfg.Token)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	id, _, _, err := client.CreateItem(ctx, item)
	if err != nil {
		return fmt.Errorf("не удалось создать элемент: %w", err)
	}

	fmt.Printf("✓ %s добавлен успешно (ID: %s)\n", itemType, id)
	return nil
}

func addCredentials(reader *bufio.Reader, name, metadata string) *proto.DataItem {
	fmt.Print("Логин/Имя пользователя: ")
	login, _ := reader.ReadString('\n')
	login = strings.TrimSpace(login)

	fmt.Print("Пароль: ")
	passwordBytes, _ := terminal.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	password := string(passwordBytes)

	fmt.Print("URL (опционально): ")
	url, _ := reader.ReadString('\n')
	url = strings.TrimSpace(url)

	return &proto.DataItem{
		Type:     proto.ItemType_CREDENTIALS,
		Name:     name,
		Metadata: metadata,
		Credentials: &proto.CredentialsData{
			Login:    login,
			Password: password,
			Url:      url,
		},
	}
}

func addText(reader *bufio.Reader, name, metadata string) *proto.DataItem {
	fmt.Println("Текстовое содержимое (нажмите Ctrl+D когда закончите):")
	var lines []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		lines = append(lines, line)
	}
	content := strings.Join(lines, "")

	return &proto.DataItem{
		Type:     proto.ItemType_TEXT,
		Name:     name,
		Metadata: metadata,
		Text: &proto.TextData{
			Content: content,
		},
	}
}

func addCard(reader *bufio.Reader, name, metadata string) *proto.DataItem {
	fmt.Print("Номер карты: ")
	number, _ := reader.ReadString('\n')
	number = strings.TrimSpace(number)

	fmt.Print("Имя держателя карты: ")
	holderName, _ := reader.ReadString('\n')
	holderName = strings.TrimSpace(holderName)

	fmt.Print("Срок действия (MM/YY): ")
	expiryDate, _ := reader.ReadString('\n')
	expiryDate = strings.TrimSpace(expiryDate)

	fmt.Print("CVV: ")
	cvvBytes, _ := terminal.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	cvv := string(cvvBytes)

	fmt.Print("Название банка (опционально): ")
	bankName, _ := reader.ReadString('\n')
	bankName = strings.TrimSpace(bankName)

	return &proto.DataItem{
		Type:     proto.ItemType_CARD,
		Name:     name,
		Metadata: metadata,
		Card: &proto.CardData{
			Number:     number,
			HolderName: holderName,
			ExpiryDate: expiryDate,
			Cvv:        cvv,
			BankName:   bankName,
		},
	}
}

func runList(cmd *cobra.Command, args []string) error {
	if !cfg.IsAuthenticated() {
		return fmt.Errorf("не аутентифицированы. Пожалуйста, выполните 'gophkeeper login' сначала")
	}

	var itemType proto.ItemType
	if len(args) > 0 {
		switch strings.ToLower(args[0]) {
		case "credentials":
			itemType = proto.ItemType_CREDENTIALS
		case "text":
			itemType = proto.ItemType_TEXT
		case "binary":
			itemType = proto.ItemType_BINARY
		case "card":
			itemType = proto.ItemType_CARD
		default:
			return fmt.Errorf("неверный тип")
		}
	}

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()
	client.SetToken(cfg.Token)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	items, err := client.ListItems(ctx, itemType)
	if err != nil {
		return fmt.Errorf("не удалось получить список элементов: %w", err)
	}

	if len(items) == 0 {
		fmt.Println("Элементы не найдены")
		return nil
	}

	fmt.Printf("Найдено %d элемент(ов):\n\n", len(items))
	for _, item := range items {
		if item.Deleted {
			continue
		}
		fmt.Printf("ID: %s\n", item.Id)
		fmt.Printf("Type: %s\n", item.Type.String())
		fmt.Printf("Name: %s\n", item.Name)
		if item.Metadata != "" {
			fmt.Printf("Metadata: %s\n", item.Metadata)
		}
		if item.UpdatedAt != nil {
			fmt.Printf("Updated: %s\n", item.UpdatedAt.Format(time.RFC3339))
		}
		fmt.Println(strings.Repeat("-", 40))
	}

	return nil
}

func runGet(cmd *cobra.Command, args []string) error {
	if !cfg.IsAuthenticated() {
		return fmt.Errorf("не аутентифицированы. Пожалуйста, выполните 'gophkeeper login' сначала")
	}

	itemID := args[0]

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()
	client.SetToken(cfg.Token)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	item, err := client.GetItem(ctx, itemID)
	if err != nil {
		return fmt.Errorf("не удалось получить элемент: %w", err)
	}

	fmt.Printf("ID: %s\n", item.Id)
	fmt.Printf("Type: %s\n", item.Type.String())
	fmt.Printf("Name: %s\n", item.Name)
	if item.Metadata != "" {
		fmt.Printf("Metadata: %s\n", item.Metadata)
	}
	fmt.Println(strings.Repeat("-", 40))

	switch item.Type {
	case proto.ItemType_CREDENTIALS:
		fmt.Printf("Login: %s\n", item.Credentials.Login)
		fmt.Printf("Password: %s\n", item.Credentials.Password)
		if item.Credentials.Url != "" {
			fmt.Printf("URL: %s\n", item.Credentials.Url)
		}
	case proto.ItemType_TEXT:
		fmt.Printf("Content:\n%s\n", item.Text.Content)
	case proto.ItemType_CARD:
		fmt.Printf("Card Number: %s\n", item.Card.Number)
		fmt.Printf("Holder Name: %s\n", item.Card.HolderName)
		fmt.Printf("Expiry Date: %s\n", item.Card.ExpiryDate)
		fmt.Printf("CVV: %s\n", item.Card.Cvv)
		if item.Card.BankName != "" {
			fmt.Printf("Bank: %s\n", item.Card.BankName)
		}
	case proto.ItemType_BINARY:
		fmt.Printf("Filename: %s\n", item.Binary.Filename)
		fmt.Printf("Size: %d bytes\n", len(item.Binary.Content))
	}

	return nil
}

func runDelete(cmd *cobra.Command, args []string) error {
	if !cfg.IsAuthenticated() {
		return fmt.Errorf("не аутентифицированы. Пожалуйста, выполните 'gophkeeper login' сначала")
	}

	itemID := args[0]

	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Вы уверены, что хотите удалить этот элемент? (yes/no): ")
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "yes" && confirm != "y" {
		fmt.Println("Удаление отменено")
		return nil
	}

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()
	client.SetToken(cfg.Token)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	item, err := client.GetItem(ctx, itemID)
	if err != nil {
		return fmt.Errorf("не удалось получить элемент: %w", err)
	}

	err = client.DeleteItem(ctx, itemID, item.Version)
	if err != nil {
		return fmt.Errorf("не удалось удалить элемент: %w", err)
	}

	fmt.Println("✓ Элемент удален успешно")
	return nil
}
