package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
    "github.com/gofiber/fiber/v2/middleware/cors"
)

//Frankfurter API
type ExchangeRate struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

type EIAResponse struct {
	Response struct {
		Data []struct {
			Period string `json:"period"`
			Value  string `json:"value"`
			Units  string `json:"units"`
		} `json:"data"`
	} `json:"response"`
}

type OilPrice struct {
	Date  string  `json:"date"`
	Price float64 `json:"price"`
	Unit  string  `json:"unit"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found; using environment variables")
	}

	apiKey := os.Getenv("EIA_API_KEY")
	if apiKey == "" {
		log.Println("Warning: EIA_API_KEY is not configured")
	}
	app := fiber.New()

	api := app.Group("/api/v1")
    
    app.Use(cors.New(cors.Config{
    AllowOrigins: "https://marketlens-web-zlot.onrender.com",
    AllowMethods: "GET,OPTIONS",
    AllowHeaders: "Origin, Content-Type, Accept",
}))

	// Health Check
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(200).JSON(fiber.Map{
			"status":  "success",
			"message": "Financial Market API is running",
		})
	})

	// Exchange Rate API
	api.Get("/exchange/usd-thb", func(c *fiber.Ctx) error {

		url := "https://api.frankfurter.dev/v2/rate/usd/thb"

		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		// ส่ง GET Request ไปยัง API ภายนอก
		resp, err := client.Get(url)

		if err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Failed to connect to exchange API",
			})
		}

		defer resp.Body.Close()

		// ตรวจสอบ Status Code จาก API ภายนอก
		if resp.StatusCode != http.StatusOK {
			return c.Status(502).JSON(fiber.Map{
				"message": "Exchange API returned an error",
			})
		}

		// แปลง JSON เป็น Go Struct
		var exchange ExchangeRate

		if err := json.NewDecoder(resp.Body).Decode(&exchange); err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Failed to decode exchange data",
			})
		}

		// ส่งข้อมูลกลับให้ Postman
		return c.Status(200).JSON(fiber.Map{
			"status": "success",
			"data": fiber.Map{
				"date":   exchange.Date,
				"base":   exchange.Base,
				"quote":  exchange.Quote,
				"rate":   exchange.Rate,
				"source": "Frankfurter API",
			},
		})
	})

	// Historical Exchange Rate API
	api.Get("/exchange/usd-thb/history", func(c *fiber.Ctx) error {

		//รับวันที่จาก Query Parameters
		from := c.Query("from")
		to := c.Query("to")

		//ตรวจสอบว่าระบุวันที่ครบหรือไม่
		if from == "" || to == "" {
			return c.Status(400).JSON(fiber.Map{
				"message": "from and to dates are required",
			})
		}

		//ตรวจสอบรูปแบบวันที่ YYYY-MM-DD
		startDate, err := time.Parse("2006-01-02", from)

		if err != nil || startDate.Format("2006-01-02") != from {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid from date format",
			})
		}

		endDate, err := time.Parse("2006-01-02", to)

		if err != nil || endDate.Format("2006-01-02") != to {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid to date format",
			})
		}

		//ตรวจสอบลำดับวันที่
		if startDate.After(endDate) {
			return c.Status(400).JSON(fiber.Map{
				"message": "from date must be before or equal to to date",
			})
		}

		//สร้าง URL สำหรับ Frankfurter API
		url := "https://api.frankfurter.dev/v2/rates" +
			"?base=USD&quotes=THB&from=" + from + "&to=" + to

		client := &http.Client{
			Timeout: 15 * time.Second,
		}

		//เรียก API ภายนอก
		resp, err := client.Get(url)

		if err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Failed to connect to exchange API",
			})
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return c.Status(502).JSON(fiber.Map{
				"message": "Exchange API returned an error",
			})
		}

		//รับข้อมูล JSON Array
		var history []ExchangeRate

		if err := json.NewDecoder(resp.Body).Decode(&history); err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Failed to decode historical data",
			})
		}

		// 8. ส่งข้อมูลกลับ Postman
		return c.Status(200).JSON(fiber.Map{
			"status": "success",
			"base":   "USD",
			"quote":  "THB",
			"from":   from,
			"to":     to,
			"count":  len(history),
			"source": "Frankfurter API",
			"data":   history,
		})
	})

	api.Get("/oil/:type/history", func(c *fiber.Ctx) error {
		oilType := c.Params("type")

		var series string
		var assetName string

		switch oilType {
		case "wti":
			series = "RWTC"
			assetName = "WTI"

		case "brent":
			series = "RBRTE"
			assetName = "Brent"

		default:
			return c.Status(404).JSON(fiber.Map{
				"message": "Oil type not supported",
			})
		}
		from := c.Query("from")
		to := c.Query("to")

		if from == "" || to == "" {
			return c.Status(400).JSON(fiber.Map{
				"message": "from and to are required",
			})
		}

		start, err := time.Parse("2006-01-02", from)
		if err != nil || start.Format("2006-01-02") != from {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid from date",
			})
		}

		end, err := time.Parse("2006-01-02", to)
		if err != nil || end.Format("2006-01-02") != to {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid to date",
			})
		}

		if start.After(end) {
			return c.Status(400).JSON(fiber.Map{
				"message": "from must not be after to",
			})
		}

		if apiKey == "" {
			return c.Status(503).JSON(fiber.Map{
				"message": "EIA API key is not configured",
			})
		}

		// Build EIA API URL
		endpoint, _ := url.Parse(
			"https://api.eia.gov/v2/petroleum/pri/spt/data/",
		)

		query := endpoint.Query()
		query.Set("api_key", apiKey)
		query.Set("frequency", "daily")
		query.Set("data[0]", "value")
		query.Set("facets[series][]", series)
		query.Set("start", from)
		query.Set("end", to)
		query.Set("sort[0][column]", "period")
		query.Set("sort[0][direction]", "asc")
		query.Set("length", "5000")
		endpoint.RawQuery = query.Encode()

		client := &http.Client{
			Timeout: 60 * time.Second,
		}

		resp, err := client.Get(endpoint.String())

		if err != nil {
			var urlErr *url.Error

			if errors.As(err, &urlErr) {
				log.Printf("EIA connection failed: %v", urlErr.Err)
			} else {
				log.Printf("EIA connection failed: %T", err)
			}

			return c.Status(502).JSON(fiber.Map{
				"message": "Cannot connect to EIA API",
			})
		}

		var eia EIAResponse
		if err := json.NewDecoder(resp.Body).Decode(&eia); err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Invalid EIA response",
			})
		}

		prices := make([]OilPrice, 0)

		for _, item := range eia.Response.Data {
			price, err := strconv.ParseFloat(item.Value, 64)
			if err != nil {
				continue
			}

			prices = append(prices, OilPrice{
				Date:  item.Period,
				Price: price,
				Unit:  item.Units,
			})
		}

		return c.JSON(fiber.Map{
			"status": "success",
			"asset":  assetName,
			"source": "U.S. EIA",
			"from":   from,
			"to":     to,
			"count":  len(prices),
			"data":   prices,
		})
	})

	// Gold Historical Price API
	api.Get("/gold/history", func(c *fiber.Ctx) error {
		from := c.Query("from")
		to := c.Query("to")

		fromDate, err := time.Parse("2006-01-02", from)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid from date. Use YYYY-MM-DD",
			})
		}

		toDate, err := time.Parse("2006-01-02", to)
		if err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Invalid to date. Use YYYY-MM-DD",
			})
		}

		if fromDate.After(toDate) {
			return c.Status(400).JSON(fiber.Map{
				"message": "From date must not be after to date",
			})
		}

		client := &http.Client{
			Timeout: 30 * time.Second,
		}

		resp, err := client.Get("https://xaus.com/api/v1/history")
		if err != nil {
			log.Printf("Gold API connection error: %v", err)
			return c.Status(502).JSON(fiber.Map{
				"message": "Cannot connect to Gold API",
			})
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return c.Status(502).JSON(fiber.Map{
				"message":         "Gold API returned an error",
				"upstream_status": resp.StatusCode,
			})
		}

		var result struct {
			Symbol string `json:"symbol"`
			Points []struct {
				Date  string  `json:"d"`
				Close float64 `json:"c"`
			} `json:"points"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
			return c.Status(502).JSON(fiber.Map{
				"message": "Cannot decode Gold API response",
			})
		}

		if result.Symbol != "XAUUSD" {
			return c.Status(502).JSON(fiber.Map{
				"message": "Unexpected gold symbol",
			})
		}

		type GoldPrice struct {
			Date  string  `json:"date"`
			Price float64 `json:"price"`
			Unit  string  `json:"unit"`
		}

		prices := make([]GoldPrice, 0)

		for _, item := range result.Points {
			date, err := time.Parse("2006-01-02", item.Date)
			if err != nil {
				continue
			}

			if date.Before(fromDate) || date.After(toDate) {
				continue
			}

			if item.Close <= 0 {
				continue
			}

			prices = append(prices, GoldPrice{
				Date:  item.Date,
				Price: item.Close,
				Unit:  "USD/oz",
			})
		}

		sort.Slice(prices, func(i, j int) bool {
			return prices[i].Date < prices[j].Date
		})

		return c.JSON(fiber.Map{
			"status": "success",
			"asset":  "Gold XAU/USD",
			"source": "XAUS",
			"from":   from,
			"to":     to,
			"count":  len(prices),
			"data":   prices,
		})
	})

	log.Println("Server running on port 3001")
	port := os.Getenv("PORT")

    if port == "" {
        port = "3001"
    }

    log.Fatal(app.Listen("0.0.0.0:" + port))
}
