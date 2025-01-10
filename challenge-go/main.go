package main

import (
    "encoding/csv" 
    "fmt"
    "log"
    "os"
    "strconv"
    "strings"
    "sync"
    "time"
    
    "github.com/joho/godotenv"
    "challenge-go/cipher"
    "challenge-go/tamboon"
)

type Donor struct {
    Name   string  
    Amount int64
}

type ChargeResult struct {
    Name    string
    Amount  int64
    Success bool
}

func init() {
    err := godotenv.Load()
    if err != nil {
        log.Fatal("Error loading .env file")
    }
}

func main() {
    if len(os.Args) < 2 {
        log.Fatal("Please provide input file path\nUsage: go run main.go <filename>")
    }

    file, err := os.Open(os.Args[1])
    if err != nil {
        log.Fatalf("Cannot open file: %v", err)
    }
    defer file.Close()

    rot128Reader, err := cipher.NewRot128Reader(file)
    if err != nil {
        log.Fatalf("Cannot create ROT128 reader: %v", err)
    }

    csvReader := csv.NewReader(rot128Reader)
    
    headers, err := csvReader.Read()
    if err != nil {
        log.Fatalf("Error reading headers: %v", err)
    }
    fmt.Printf("Headers: %v\n", headers)

    var totalAmount, successAmount, failAmount int64
    var totalCount, successCount, failCount int

    top3 := []Donor{
        {Name: "", Amount: 0},
        {Name: "", Amount: 0},
        {Name: "", Amount: 0},
    }

    fmt.Println("performing donations...")

    resultChan := make(chan ChargeResult)
    var wg sync.WaitGroup

    go func() {
        rateLimit := time.Tick(200 * time.Millisecond)

        for {
            record, err := csvReader.Read()
            if err != nil {
                break
            }

            <-rateLimit

            name := record[0]
            amount, err := strconv.ParseInt(record[1], 10, 64)
            if err != nil {
                log.Printf("Invalid amount for %s: %v", name, err)
                failCount++
                continue
            }

            wg.Add(1)
            go opnCreateCharge(
                name,
                record[2],      // Card number
                record[3],      // Security code 
                record[4],      // Month
                record[5],      // Year
                amount,
                resultChan,
                &wg,
            )

            totalCount++
            totalAmount += amount
        }
        
        wg.Wait()
        close(resultChan)
    }()

    for result := range resultChan {
        if result.Success {
            successCount++
            successAmount += result.Amount
        } else {
            failCount++
            failAmount += result.Amount
        }

        if result.Amount > top3[0].Amount {
            top3[2] = top3[1]
            top3[1] = top3[0]
            top3[0] = Donor{Name: result.Name, Amount: result.Amount}
        } else if result.Amount > top3[1].Amount {
            top3[2] = top3[1]
            top3[1] = Donor{Name: result.Name, Amount: result.Amount}
        } else if result.Amount > top3[2].Amount {
            top3[2] = Donor{Name: result.Name, Amount: result.Amount}
        }
    }

    average := totalAmount
    if totalCount > 0 {
        average = totalAmount/int64(totalCount)
    }

    fmt.Println("done.\n")
    fmt.Printf("       total received: %s\n", formatAmount(totalAmount))
    fmt.Printf(" successfully donated: %s\n", formatAmount(successAmount))
    fmt.Printf("      faulty donation: %s\n\n", formatAmount(failAmount))
    fmt.Printf("   average per person: %s\n", formatAmount(average))
    fmt.Printf("           top donors: %s\n", top3[0].Name)

    nameIndent := strings.Repeat(" ", 22)
    for _, donor := range top3[1:] {
        if donor.Amount > 0 {
            fmt.Printf("%s %s\n", nameIndent, donor.Name)
        }
    }
}

func opnCreateCharge(name, card, code, month, year string, amount int64, resultChan chan<- ChargeResult, wg *sync.WaitGroup) {
    defer wg.Done()
    
    charge, err := opn.NewOpnCharge(name, card, code, month, year)
    if err != nil {
        // log.Printf("Failed to create charge for %s: %v", name, err)
        resultChan <- ChargeResult{Name: name, Amount: amount, Success: false}
        return
    }

    err = charge.CreateCharge(amount)
    if err != nil {
        // log.Printf("Failed to process charge for %s: %v", name, err)
        resultChan <- ChargeResult{Name: name, Amount: amount, Success: false}
    } else {
        // log.Printf("Successful charge for %s", name)
        resultChan <- ChargeResult{Name: name, Amount: amount, Success: true}
    }
}

func formatAmount(amount int64) string {
    amountInBaht := float64(amount) / 100.0
    str := fmt.Sprintf("%.2f", amountInBaht)
    
    parts := strings.Split(str, ".")
    intPart := parts[0]
    decPart := parts[1]
    
    var result []byte
    for i := len(intPart) - 1; i >= 0; i-- {
        if len(result) > 0 && (len(intPart)-i-1)%3 == 0 {
            result = append([]byte{','}, result...)
        }
        result = append([]byte{intPart[i]}, result...)
    }
    
    return fmt.Sprintf("THB %12s", string(result) + "." + decPart)
}
