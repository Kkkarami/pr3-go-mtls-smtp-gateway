package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	"pr3-go-mtls-smtp-gateway/email"
)

func main() {
	cert, err := tls.LoadX509KeyPair("certs/server.crt", "certs/server.key")
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося завантажити сертифікат сервера:", err)
	}

	caCert, err := os.ReadFile("certs/ca.crt")
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося прочитати Root CA:", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("[ПОМИЛКА] Не вдалося додати Root CA")
	}

	serverTLSConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS13,
	}

	listener, err := tls.Listen("tcp", ":8443", serverTLSConfig)
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося запустити сервер:", err)
	}
	defer listener.Close()

	fmt.Println("=== Захищений шлюз критичних сповіщень ===")
	fmt.Println("[СЕРВЕР] Root CA успішно завантажено")
	fmt.Println("[СЕРВЕР] mTLS-слухач відкрито на порту :8443")
	fmt.Println("[SMTP] Підключення до Mailpit: localhost:1025")

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("[ПОМИЛКА ПІДКЛЮЧЕННЯ]", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	tlsConn, ok := conn.(*tls.Conn)
	if !ok {
		return
	}

	if err := tlsConn.Handshake(); err != nil {
		log.Println("[ВІДХИЛЕНО] Помилка TLS-рукостискання:", err)
		return
	}

	fmt.Printf("[ПІДКЛЮЧЕННЯ] Встановлено захищене з'єднання від %s\n", conn.RemoteAddr())

	reader := bufio.NewReader(conn)
	message, err := reader.ReadString('\n')
	if err != nil {
		log.Println("[ПОМИЛКА ЧИТАННЯ]", err)
		return
	}

	message = strings.TrimSpace(message)
	eventTime := time.Now()

	fmt.Printf("[ПОВІДОМЛЕННЯ] Отримано інцидент: %s\n", message)

	err = email.SendAlert(message, eventTime)
	if err != nil {
		log.Println("[SMTP ПОМИЛКА] Не вдалося надіслати email:", err)

		_, writeErr := conn.Write([]byte("[SERVER]: ALERT RECEIVED, BUT EMAIL FAILED.\n"))
		if writeErr != nil {
			log.Println("[ПОМИЛКА ВІДПОВІДІ]", writeErr)
		}
		return
	}

	fmt.Println("[SMTP] Email успішно надіслано черговому інженеру")

	response := "[SERVER]: ALERT RECEIVED AND EMAIL SENT.\n"
	_, err = conn.Write([]byte(response))
	if err != nil {
		log.Println("[ПОМИЛКА ВІДПОВІДІ]", err)
		return
	}

	fmt.Println("[СЕРВЕР] Підтвердження надіслано клієнту")
}