package opn

import (
    "errors"
    "fmt"
    "os"
    "time"
    // "log"
    "net/http"
    "net/url"
    "strings"
    "encoding/json"
    "challenge-go/models"
    "strconv"
)

type OpnCharge struct { 
    name         string 
    number       string 
    securityCode string 
    month        string 
    year         string
}

type RetryConfig struct {
    maxRetries  int
    retryDelay  time.Duration
}

func NewOpnCharge(name, number, securityCode, month, year string) (*OpnCharge, error) {
    if name == "" || number == "" || securityCode == "" || month == "" || year == "" {
        return nil, errors.New("all fields are required")
    }

    return &OpnCharge{
        name:         name, 
        number:       number,
        securityCode: securityCode,
        month:        month,
        year:         year,
    }, nil
}

func (c *OpnCharge) CreateCharge(amount int64) error {
    var maxRetries = 1
    var retryDelay = 1 * time.Second

    var lastErr error

    for attempt := 0; attempt <= maxRetries; attempt++ {
        if attempt > 0 {
            time.Sleep(retryDelay * time.Duration(attempt))
            // log.Printf("Retry attempt %d for %s", attempt, c.name)
        }

        client := &http.Client{}

        // get token
        data := url.Values{}
        data.Set("card[name]", c.name)
        data.Set("card[number]", c.number)
        data.Set("card[security_code]", c.securityCode)
        data.Set("card[expiration_month]", c.month)
        data.Set("card[expiration_year]", c.year)

        req, err := http.NewRequest(
            "POST",
            "https://vault.omise.co/tokens",
            strings.NewReader(data.Encode()),
        )
        if err != nil {
            return fmt.Errorf("get token: error creating request for %s: %v", c.name, err)
        }

        req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
        req.SetBasicAuth(os.Getenv("OPN_PUBLIC_KEY"), "")

        resp, err := client.Do(req)
        if err != nil {
            return fmt.Errorf("get token: error calling  %s: %v", c.name, err)
        }
        defer resp.Body.Close()

        if resp.StatusCode == http.StatusTooManyRequests {
            lastErr = fmt.Errorf("rate limit exceeded (429)")
            continue
        }

        if resp.StatusCode != http.StatusOK {
            lastErr = fmt.Errorf("request failed with status: %d", resp.StatusCode)
            return fmt.Errorf("get token: error calling API for %s: %v", c.name, err)
        }
        
        var tokenResp models.TokenResponse
        if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
            return fmt.Errorf("get token: error decoding response: %v", err)
        }

        // changes request
        capture := url.Values{}
        capture.Set("amount", strconv.FormatInt(amount, 10))
        capture.Set("currency", "thb")
        capture.Set("card",tokenResp.ID)

        captureReq, err := http.NewRequest(
            "POST",
            "https://api.omise.co/charges",
            strings.NewReader(capture.Encode()),
        )
        if err != nil {
            return fmt.Errorf("changes request: error creating request for %s: %v", c.name, err)
        }

        captureReq.Header.Add("Content-Type", "application/x-www-form-urlencoded")
        captureReq.SetBasicAuth(os.Getenv("OPN_SECRET_KEY"), "")

        captureResp, err := client.Do(captureReq)
        if err != nil {
            return fmt.Errorf("changes request: error calling API for %s: %v", c.name, err)
        }
        defer captureResp.Body.Close()

        if captureResp.StatusCode == http.StatusTooManyRequests {
            lastErr = fmt.Errorf("changes request: rate limit exceeded (429)")
            continue
        }

        if captureResp.StatusCode == http.StatusOK {
            return nil
        }
        lastErr = fmt.Errorf("request failed with status: %d", captureResp.StatusCode)
    }
    return fmt.Errorf("all retry failed: %v", lastErr)
}
