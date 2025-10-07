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
)

// registerCmd представляет команду регистрации
var registerCmd = &cobra.Command{
	Use:   "register",
	Short: "Зарегистрировать новый аккаунт пользователя",
	Long:  `Зарегистрировать новый аккаунт пользователя на сервере GophKeeper.`,
	RunE:  runRegister,
}

// loginCmd представляет команду входа
var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Войти в аккаунт",
	Long:  `Аутентифицироваться на сервере GophKeeper и сохранить токен сессии.`,
	RunE:  runLogin,
}

// logoutCmd представляет команду выхода
var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Выйти из аккаунта",
	Long:  `Удалить сохраненный токен аутентификации.`,
	RunE:  runLogout,
}

func init() {
	rootCmd.AddCommand(registerCmd)
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
}

func runRegister(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Имя пользователя: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("не удалось прочитать имя пользователя: %w", err)
	}
	username = strings.TrimSpace(username)

	fmt.Print("Email: ")
	email, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("не удалось прочитать email: %w", err)
	}
	email = strings.TrimSpace(email)

	fmt.Print("Пароль: ")
	passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("не удалось прочитать пароль: %w", err)
	}
	fmt.Println()
	password := string(passwordBytes)

	fmt.Print("Подтвердите пароль: ")
	confirmBytes, err := terminal.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("не удалось прочитать подтверждение пароля: %w", err)
	}
	fmt.Println()
	confirm := string(confirmBytes)

	if password != confirm {
		return fmt.Errorf("пароли не совпадают")
	}

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userID, token, err := client.Register(ctx, username, email, password)
	if err != nil {
		return fmt.Errorf("ошибка регистрации: %w", err)
	}

	cfg.UserID = userID
	cfg.Token = token
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("не удалось сохранить конфигурацию: %w", err)
	}

	fmt.Println("✓ Регистрация успешна!")
	fmt.Printf("Добро пожаловать, %s!\n", username)

	return nil
}

func runLogin(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Имя пользователя: ")
	username, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("не удалось прочитать имя пользователя: %w", err)
	}
	username = strings.TrimSpace(username)

	fmt.Print("Пароль: ")
	passwordBytes, err := terminal.ReadPassword(int(syscall.Stdin))
	if err != nil {
		return fmt.Errorf("не удалось прочитать пароль: %w", err)
	}
	fmt.Println()
	password := string(passwordBytes)

	client, err := api.NewClient(cfg.ServerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к серверу: %w", err)
	}
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	userID, token, requiresOTP, err := client.Login(ctx, username, password, "")
	if err != nil {
		return fmt.Errorf("ошибка входа: %w", err)
	}

	if requiresOTP {
		fmt.Print("OTP код: ")
		otpCode, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("не удалось прочитать OTP код: %w", err)
		}
		otpCode = strings.TrimSpace(otpCode)

		userID, token, _, err = client.Login(ctx, username, password, otpCode)
		if err != nil {
			return fmt.Errorf("ошибка входа с OTP: %w", err)
		}
	}

	cfg.UserID = userID
	cfg.Token = token
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("не удалось сохранить конфигурацию: %w", err)
	}

	fmt.Println("✓ Вход выполнен успешно!")
	fmt.Printf("С возвращением, %s!\n", username)

	return nil
}

func runLogout(cmd *cobra.Command, args []string) error {
	cfg.UserID = ""
	cfg.Token = ""
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("не удалось сохранить конфигурацию: %w", err)
	}

	fmt.Println("✓ Выход выполнен успешно")
	return nil
}
