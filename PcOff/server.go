package main

import (
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"runtime"
	"strings"
)

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/shutdown", handleShutdown)

	ip := getLocalIP()
	addr := ip + ":8080"

	fmt.Println("=================================")
	fmt.Println("Сервер запущен!")
	fmt.Printf("Откройте в браузере телефона: http://%s\n", addr) // Адрес который нужно ввести в браузере телефона
	fmt.Println("Нажмите кнопку для выключения компьютера")
	fmt.Println("Для остановки сервера нажмите Ctrl+C")
	fmt.Println("=================================")

	// ListenAndServe блокирует выполнение и слушает входящие запросы
	err := http.ListenAndServe(addr, nil)
	if err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}

// Функция получения локального IP-адреса
func getLocalIP() string {
	// Пробуем получить IP через подключение к внешнему адресу
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		defer conn.Close()
		localAddr := conn.LocalAddr().(*net.UDPAddr)
		return localAddr.IP.String()
	}

	// Если не получилось - перебираем интерфейсы вручную
	interfaces, err := net.Interfaces()
	if err != nil {
		return "0.0.0.0"
	}

	for _, iface := range interfaces {
		// Пропускаем выключенные интерфейсы
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		// Пропускаем loopback
		if iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip4 := ipNet.IP.To4()
			if ip4 == nil {
				continue
			}

			// Пропускаем автоматические адреса (169.254.x.x)
			if strings.HasPrefix(ip4.String(), "169.254.") {
				continue
			}

			// Пропускаем loopback
			if ip4.IsLoopback() {
				continue
			}

			return ip4.String()
		}
	}

	return "0.0.0.0" // Если ничего не нашли возвращем 0
}

// HTML-код страницы с кнопкой выключения написанный нейронкой
func handleIndex(w http.ResponseWriter, r *http.Request) {
	page := `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Управление компьютером</title>
    <style>
        body {
            display: flex;
            justify-content: center;
            align-items: center;
            height: 100vh;
            margin: 0;
            background-color: #1a1a2e;
            font-family: Arial, sans-serif;
        }
        .container {
            text-align: center;
            padding: 30px;
            background-color: #16213e;
            border-radius: 15px;
            box-shadow: 0 10px 30px rgba(0,0,0,0.5);
        }
        h1 {
            color: #e94560;
            margin-bottom: 30px;
            font-size: 24px;
        }
        .shutdown-btn {
            display: inline-block;
            padding: 20px 50px;
            background-color: #e94560;
            color: white;
            text-decoration: none;
            border-radius: 50px;
            font-size: 20px;
            font-weight: bold;
            transition: background-color 0.3s ease;
            border: none;
            cursor: pointer;
        }
        .shutdown-btn:hover {
            background-color: #c23152;
        }
        .warning {
            color: #a0a0a0;
            margin-top: 20px;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>🖥️ Управление ПК</h1>
        <button class="shutdown-btn" onclick="shutdownPC()">
            ⚡ ВЫКЛЮЧИТЬ КОМПЬЮТЕР
        </button>
        <p class="warning">Компьютер выключится через 3 секунды</p>
    </div>

    <script>
        function shutdownPC() {
            if (confirm("Вы уверены, что хотите выключить компьютер?")) {
                fetch("/shutdown")
                    .then(response => response.text())
                    .then(data => {
                        alert(data);
                    })
                    .catch(error => {
                        alert("Ошибка: " + error);
                    });
            }
        }
    </script>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	// Не экранируем HTML, чтобы страница отображалась правильно
	fmt.Fprint(w, page)
}

func handleShutdown(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Получена команда выключения!")

	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("shutdown", "/s", "/t", "3")
	case "linux":
		cmd = exec.Command("shutdown", "now")
	case "darwin":
		cmd = exec.Command("shutdown", "-h", "now")
	default:
		http.Error(w, "Неизвестная операционная система", 500)
		return
	}

	err := cmd.Run()
	if err != nil {
		http.Error(w, "Ошибка выключения: "+err.Error(), 500)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, "Компьютер выключается через 3 секунды!")
}
