// GophKeeper Сервер
//
// Сервер GophKeeper обеспечивает безопасное хранение учетных данных пользователей, текстовых заметок,
// бинарных данных и информации о банковских картах. Использует gRPC для клиент-серверного взаимодействия,
// PostgreSQL для постоянного хранения и шифрование AES-256-GCM для данных.
//
// Возможности:
//   - Регистрация и аутентификация пользователей с JWT токенами
//   - Двухфакторная аутентификация с поддержкой OTP
//   - Зашифрованное хранение данных
//   - Синхронизация данных между несколькими клиентами
//
// Использование:
//
//	./server
//
// Конфигурация через переменные окружения:
//   - SERVER_HOST: Адрес привязки сервера (по умолчанию: 0.0.0.0)
//   - SERVER_PORT: Порт сервера (по умолчанию: 50051)
//   - DB_HOST: Хост PostgreSQL (по умолчанию: localhost)
//   - DB_PORT: Порт PostgreSQL (по умолчанию: 5432)
//   - DB_USER: Пользователь PostgreSQL (по умолчанию: postgres)
//   - DB_PASSWORD: Пароль PostgreSQL
//   - DB_NAME: Имя базы данных PostgreSQL (по умолчанию: gophkeeper)
//   - JWT_SECRET: Секретный ключ для подписи JWT токенов (обязательно)
//   - ENCRYPTION_KEY: Мастер-ключ шифрования, должен быть 32 символа (обязательно)
package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"gophkeeper/internal/server/api"
	"gophkeeper/internal/server/auth"
	"gophkeeper/internal/server/config"
	"gophkeeper/internal/server/db"
	"gophkeeper/internal/server/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Не удалось загрузить конфигурацию: %v", err)
	}

	log.Printf("Запуск сервера GophKeeper на %s", cfg.Server.GetAddress())

	store, err := db.NewStore(cfg.Database.GetDSN())
	if err != nil {
		log.Fatalf("Не удалось подключиться к базе данных: %v", err)
	}
	defer store.Close()
	log.Println("Соединение с базой данных установлено")

	jwtManager := auth.NewJWTManager(cfg.Auth.JWTSecret, cfg.Auth.TokenDuration)

	svc, err := service.NewService(store, jwtManager, []byte(cfg.Auth.EncryptionKey))
	if err != nil {
		log.Fatalf("Не удалось инициализировать сервис: %v", err)
	}

	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(10 * 1024 * 1024), // 10MB максимальный размер сообщения для бинарных данных
	)

	apiServer := api.NewServer(svc)
	api.RegisterServer(grpcServer, apiServer)

	reflection.Register(grpcServer)

	listener, err := net.Listen("tcp", cfg.Server.GetAddress())
	if err != nil {
		log.Fatalf("Не удалось создать listener: %v", err)
	}

	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("Завершение работы сервера...")
		grpcServer.GracefulStop()
		log.Println("Сервер остановлен")
	}()

	log.Printf("Сервер GophKeeper слушает на %s", cfg.Server.GetAddress())
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}

func init() {
	fmt.Println(`
   ____             _     _  __                           
  / ___| ___  _ __ | |__ | |/ /___  ___ _ __   ___ _ __  
 | |  _ / _ \| '_ \| '_ \| ' // _ \/ _ \ '_ \ / _ \ '__| 
 | |_| | (_) | |_) | | | | . \  __/  __/ |_) |  __/ |    
  \____|\___/| .__/|_| |_|_|\_\___|\___| .__/ \___|_|    
             |_|                        |_|               
                                                          
     Система безопасного управления паролями и данными
	`)
}
