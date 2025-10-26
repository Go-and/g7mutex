package main

import (
    "fmt"
    "sync"
    
)

type SafeCounter struct {
    mu    sync.Mutex
    value int
}

// Increment безопасно увеличивает счетчик
func (c *SafeCounter) Increment() {
    c.mu.Lock()         // Захватываем мьютекс
    defer c.mu.Unlock() // Гарантируем освобождение мьютекса
    c.value++
}

// Value безопасно возвращает значение счетчика
func (c *SafeCounter) Value() int {
    c.mu.Lock()         // Захватываем мьютекс
    defer c.mu.Unlock() // Гарантируем освобождение мьютекса
    return c.value
}

func main() {
    counter := SafeCounter{}
    
    // Запускаем несколько горутин для конкурентного доступа
    var wg sync.WaitGroup
    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }
    
    wg.Wait()
    fmt.Printf("Final counter value: %d\n", counter.Value())
}