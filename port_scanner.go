
package main

import (
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

func worker(ports chan int, wg *sync.WaitGroup, results chan int, target string) {
	defer wg.Done()
	for p := range ports {
		address := fmt.Sprintf("%s:%d", target, p)
		// Пытаемся установить соединение с таймаутом 1 секунда
		conn, err := net.DialTimeout("tcp", address, 1*time.Second)
		if err == nil {
			conn.Close()
			results <- p // Порт открыт
		}
	}
}

func main() {
	target := "scanme.nmap.org" // Тестовый хост (разрешен для сканирования)
	startPort := 1
	endPort := 1024
	numWorkers := 100 // Количество параллельных потоков (горутин)

	fmt.Printf("Scanning %s from port %d to %d using %d workers...\n", target, startPort, endPort, numWorkers)
	startTime := time.Now()

	ports := make(chan int, numWorkers)
	results := make(chan int)
	var wg sync.WaitGroup

	// Запуск воркеров
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(ports, &wg, results, target)
	}

	// Отправка задач (портов) в канал
	go func() {
		for i := startPort; i <= endPort; i++ {
			ports <- i
		}
		close(ports)
	}()

	// Сбор результатов в отдельной горутине
	var openPorts []int
	go func() {
		for p := range results {
			openPorts = append(openPorts, p)
		}
	}()

	// Ожидание завершения всех воркеров
	wg.Wait()
	close(results) // Закрываем канал результатов, чтобы завершить сборщик

	// Вывод
	elapsed := time.Since(startTime)
	sort.Ints(openPorts)
	
	fmt.Printf("\nScan completed in %v.\n", elapsed)
	fmt.Printf("Found %d open ports:\n", len(openPorts))
	for _, p := range openPorts {
		fmt.Printf(" - Port %d is open\n", p)
	}
}
