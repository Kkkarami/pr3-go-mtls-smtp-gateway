package main

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"os"
)

func main() {
	fmt.Println("=== Агент диспетчеризації (mTLS Client) ===")

	clientCert, err := tls.LoadX509KeyPair("certs/client.crt", "certs/client.key")
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося завантажити сертифікат клієнта:", err)
	}

	caCert, err := os.ReadFile("certs/ca.crt")
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося прочитати Root CA:", err)
	}

	caCertPool := x509.NewCertPool()
	if !caCertPool.AppendCertsFromPEM(caCert) {
		log.Fatal("[ПОМИЛКА] Не вдалося додати Root CA")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{clientCert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS13,
	}

	fmt.Println("[КЛІЄНТ] Сертифікат клієнта завантажено")
	fmt.Println("[КЛІЄНТ] Підключення до шлюзу 127.0.0.1:8443...")

	conn, err := tls.Dial("tcp", "127.0.0.1:8443", tlsConfig)
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося встановити mTLS-з'єднання:", err)
	}
	defer conn.Close()

	fmt.Println("[КЛІЄНТ] mTLS-рукостискання успішне.")

	message := "CRITICAL_ERROR: Database connection timeout on node-04"

	fmt.Println("[КЛІЄНТ] Відправка алерту:", message)

	_, err = fmt.Fprintln(conn, message)
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося надіслати повідомлення:", err)
	}

	var response [256]byte
	n, err := conn.Read(response[:])
	if err != nil {
		log.Fatal("[ПОМИЛКА] Не вдалося отримати відповідь:", err)
	}

	fmt.Println("[КЛІЄНТ] Відповідь від сервера:", string(response[:n]))
	fmt.Println("[КЛІЄНТ] Сесію успішно завершено.")
}
