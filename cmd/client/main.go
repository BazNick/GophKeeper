// GophKeeper Клиент
//
// Клиент GophKeeper - это интерфейс командной строки для безопасного хранения и управления:
//   - Учетными данными логин/пароль
//   - Текстовыми заметками
//   - Бинарными файлами
//   - Информацией о банковских картах
//
// Все данные зашифрованы и синхронизированы с сервером GophKeeper.
//
// Использование:
//
//	gophkeeper [команда]
//
// Доступные команды:
//
//	register    Зарегистрировать новый аккаунт пользователя
//	login       Войти в аккаунт
//	logout      Выйти из аккаунта
//	add         Добавить новый элемент данных
//	list        Показать все элементы данных
//	get         Получить конкретный элемент данных
//	delete      Удалить элемент данных
//	sync        Синхронизировать данные с сервером
//	version     Показать информацию о версии
//
// Примеры:
//
//	# Зарегистрировать новый аккаунт
//	gophkeeper register
//
//	# Войти
//	gophkeeper login
//
//	# Добавить учетные данные
//	gophkeeper add credentials
//
//	# Показать все учетные данные
//	gophkeeper list credentials
//
//	# Получить конкретный элемент
//	gophkeeper get <item-id>
//
//	# Синхронизировать с сервером
//	gophkeeper sync
//
// Конфигурация:
//
// Клиент хранит свою конфигурацию в ~/.gophkeeper/config.json
//
// Информация о сборке:
//
// Версия и дата сборки могут быть установлены во время компиляции:
//
//	go build -ldflags "-X main.buildVersion=v1.0.0 -X 'main.buildDate=$(date)'"
package main

import (
	"fmt"
	"os"

	"gophkeeper/internal/client/ui"
)

var (
	buildVersion = "dev"
	buildDate = "unknown"
)

func main() {
	ui.SetVersion(buildVersion, buildDate)

	if err := ui.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
		os.Exit(1)
	}
}
