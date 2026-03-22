package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"fmt" // Pastikan package "fmt" ada di bagian import paling atas!

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// 1. Definisi Model / Struct (Mewakili tabel 'spareparts' di PostgreSQL)
type Sparepart struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Stock     int       `json:"stock"`
	Price     float64   `json:"price"`
	CreatedAt time.Time `json:"created_at"`
}

// Model untuk tabel customers
type Customer struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone" gorm:"unique"`
	Address   string    `json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

// Model untuk tabel service_tickets
type ServiceTicket struct {
	ID             uint      `json:"id" gorm:"primaryKey"`
	TicketNumber   string    `json:"ticket_number" gorm:"unique"`
	CustomerID     uint      `json:"customer_id"`
	Customer       Customer  `json:"customer" gorm:"foreignKey:CustomerID"` // <-- Tambahkan baris ini
	DeviceCategory string    `json:"device_category"`
	DeviceBrand    string    `json:"device_brand"`
	DeviceModel    string    `json:"device_model"`
	Complaint      string    `json:"complaint"`
	Status         string    `json:"status"`
	ServiceFee     float64   `json:"service_fee"`
	TechnicianName string    `json:"technician_name"` // <-- Tambahkan baris ini
	CreatedAt      time.Time `json:"created_at"`
}

// Model untuk tabel transactions (Kasir)
type Transaction struct {
	ID            uint          `json:"id" gorm:"primaryKey"`
	TicketID      uint          `json:"ticket_id"`
	Ticket        ServiceTicket `json:"ticket" gorm:"foreignKey:TicketID"` // <-- Tambahkan baris ini
	TotalAmount   float64       `json:"total_amount"`
	AmountPaid    float64       `json:"amount_paid"`
	PaymentStatus string        `json:"payment_status"`
	CreatedAt     time.Time     `json:"created_at"`
}

// Struct untuk menangkap data dari Flutter saat Bayar
type CheckoutRequest struct {
	TicketID    uint    `json:"ticket_id"`
	TotalAmount float64 `json:"total_amount"`
	AmountPaid  float64 `json:"amount_paid"`
}

// Struct khusus untuk menerima data JSON dari Flutter (Gabungan form)
type TicketRequest struct {
	CustomerName    string `json:"customer_name"`
	CustomerPhone   string `json:"customer_phone"`
	CustomerAddress string `json:"customer_address"`
	DeviceCategory  string `json:"device_category"`
	DeviceBrand     string `json:"device_brand"`
	DeviceModel     string `json:"device_model"`
	Complaint       string `json:"complaint"`
}

var DB *gorm.DB

func main() {
	// 2. Load konfigurasi dari file .env
	err := godotenv.Load()
	if err != nil {
		log.Println("Peringatan: File .env tidak ditemukan, menggunakan environment default")
	}

	// dsn := os.Getenv("DATABASE_URL")
	dsn := "host=db.zvnykrfyokiazqkvpmov.supabase.co user=postgres password=Enjangroym4n. dbname=postgres port=5432 sslmode=require"

	// 3. Membuka koneksi ke PostgreSQL Supabase
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Gagal terkoneksi ke database:", err)
	}
	log.Println("Berhasil terhubung ke Supabase PostgreSQL!")

	// 4. Inisialisasi Gin Router
	r := gin.Default()

	// --- TAMBAHKAN 3 BARIS KODE INI ---
	// Ini memberikan izin agar Flutter Web boleh mengambil data dari API ini
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	r.Use(cors.New(config))

	// 5. Membuat Endpoint (Routing)
	api := r.Group("/api")
	{
		// Endpoint untuk mengambil semua data sparepart (GET /api/spareparts)
		api.GET("/spareparts", getSpareparts)

		// Endpoint untuk menambah data sparepart baru (POST /api/spareparts)
		api.POST("/spareparts", createSparepart)

		// Endpoint untuk membuat tiket servis baru
		api.POST("/tickets", createTicket)

		// Endpoint Papan Antrean
		api.GET("/tickets", getTickets)
		api.PATCH("/tickets/:id/status", updateTicketStatus)

		// Endpoint untuk Modul Kasir
		api.GET("/tickets/search/:number", searchTicket)
		api.POST("/checkout", processCheckout)

		// Endpoint untuk Dashboard
		api.GET("/dashboard", getDashboardStats)

		// Endpoint untuk Buku Besar (Finance)
		api.GET("/finance/ledger", getLedger)

		// Endpoint untuk KPI Teknisi
		api.GET("/kpi", getKPI)

		// Endpoint untuk CRM dan Master Harga
		api.GET("/customers", getCustomers)
		api.PATCH("/spareparts/:id/price", updateSparepartPrice)
	}

	// 6. Jalankan server di port 8080
	log.Println("Server berjalan di http://localhost:8080")
	// Mengambil port otomatis dari Railway, jika tidak ada gunakan 8080 (untuk lokal)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server berjalan di port: " + port)
	r.Run(":" + port)
}

// --- HANDLER FUNCTIONS ---

func getSpareparts(c *gin.Context) {
	var spareparts []Sparepart

	// Query 'SELECT * FROM spareparts' menggunakan GORM
	result := DB.Find(&spareparts)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Berhasil mengambil data stok",
		"data":    spareparts,
	})
}

func createSparepart(c *gin.Context) {
	var input Sparepart

	// Menangkap JSON dari body request dan memasukannya ke struct 'input'
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Menetapkan waktu saat ini
	input.CreatedAt = time.Now()

	// Query 'INSERT INTO spareparts...' menggunakan GORM
	result := DB.Create(&input)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Berhasil menambahkan sparepart baru",
		"data":    input,
	})
}

func createTicket(c *gin.Context) {
	var req TicketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Cari atau Buat Customer berdasarkan Nomor HP
	var customer Customer
	result := DB.Where("phone = ?", req.CustomerPhone).First(&customer)

	if result.Error != nil { // Jika customer belum ada, buat baru
		customer = Customer{
			Name:      req.CustomerName,
			Phone:     req.CustomerPhone,
			Address:   req.CustomerAddress,
			CreatedAt: time.Now(),
		}
		DB.Create(&customer)
	} else { // Jika sudah ada, update namanya barangkali ada perubahan
		customer.Name = req.CustomerName
		customer.Address = req.CustomerAddress
		DB.Save(&customer)
	}

	// 2. Buat Nomor Tiket Otomatis (Format: TCK-Timestamp)
	ticketNum := fmt.Sprintf("TCK-%d", time.Now().Unix())

	// 3. Simpan Tiket Servis
	ticket := ServiceTicket{
		TicketNumber:   ticketNum,
		CustomerID:     customer.ID,
		DeviceCategory: req.DeviceCategory,
		DeviceBrand:    req.DeviceBrand,
		DeviceModel:    req.DeviceModel,
		Complaint:      req.Complaint,
		Status:         "WAITING", // Status awal selalu menunggu
		CreatedAt:      time.Now(),
	}

	if err := DB.Create(&ticket).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat tiket: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Tiket servis berhasil dibuat",
		"ticket_number": ticketNum,
	})
}

// Mengambil semua tiket beserta data pelanggannya
func getTickets(c *gin.Context) {
	var tickets []ServiceTicket
	// Preload("Customer") digunakan untuk melakukan JOIN tabel otomatis ke tabel customers
	if err := DB.Preload("Customer").Order("created_at desc").Find(&tickets).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tickets})
}

// Struct untuk menerima request update status
type UpdateStatusRequest struct {
	Status string `json:"status"`
}

// Mengubah status tiket (WAITING -> IN_PROGRESS -> DONE)
func updateTicketStatus(c *gin.Context) {
	id := c.Param("id")
	var req UpdateStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := DB.Model(&ServiceTicket{}).Where("id = ?", id).Update("status", req.Status).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update status: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Status berhasil diubah"})
}

// Mencari tiket berdasarkan Nomor Tiket
func searchTicket(c *gin.Context) {
	number := c.Param("number")
	var ticket ServiceTicket

	// Cari tiket dan gabungkan dengan data customer
	if err := DB.Preload("Customer").Where("ticket_number = ?", number).First(&ticket).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Tiket tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": ticket})
}

// Memproses pembayaran Kasir
func processCheckout(c *gin.Context) {
	var req CheckoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Simpan data ke tabel transactions
	tx := Transaction{
		TicketID:      req.TicketID,
		TotalAmount:   req.TotalAmount,
		AmountPaid:    req.AmountPaid,
		PaymentStatus: "PAID",
		CreatedAt:     time.Now(),
	}

	if err := DB.Create(&tx).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan transaksi"})
		return
	}

	// 2. Ubah status tiket menjadi COMPLETED (Sudah Diambil)
	DB.Model(&ServiceTicket{}).Where("id = ?", req.TicketID).Update("status", "COMPLETED")

	c.JSON(http.StatusOK, gin.H{"message": "Pembayaran berhasil dicatat"})
}

// Struct untuk format balasan Dashboard
type DashboardStats struct {
	TotalIncome      float64         `json:"total_income"`
	ActiveTickets    int64           `json:"active_tickets"`
	CompletedTickets int64           `json:"completed_tickets"`
	RecentTickets    []ServiceTicket `json:"recent_tickets"`
}

func getDashboardStats(c *gin.Context) {
	var stats DashboardStats

	// 1. Hitung Total Pendapatan (Hanya dari transaksi yang PAID)
	// COALESCE digunakan agar jika belum ada transaksi, hasilnya 0 (bukan error/null)
	DB.Model(&Transaction{}).Where("payment_status = ?", "PAID").Select("COALESCE(SUM(total_amount), 0)").Scan(&stats.TotalIncome)

	// 2. Hitung Tiket yang Sedang Aktif (WAITING & IN_PROGRESS)
	DB.Model(&ServiceTicket{}).Where("status IN ?", []string{"WAITING", "IN_PROGRESS"}).Count(&stats.ActiveTickets)

	// 3. Hitung Tiket yang Sudah Selesai/Diambil (DONE & COMPLETED)
	DB.Model(&ServiceTicket{}).Where("status IN ?", []string{"DONE", "COMPLETED"}).Count(&stats.CompletedTickets)

	// 4. Ambil 5 Tiket Terbaru untuk history
	DB.Preload("Customer").Order("created_at desc").Limit(5).Find(&stats.RecentTickets)

	c.JSON(http.StatusOK, gin.H{"data": stats})
}

// Mengambil semua riwayat transaksi beserta detail tiket dan pelanggannya
func getLedger(c *gin.Context) {
	var transactions []Transaction

	// Preload bertingkat: Ambil Transaksi -> Ambil Tiketnya -> Ambil Customer dari Tiket tersebut
	if err := DB.Preload("Ticket").Preload("Ticket.Customer").Order("created_at desc").Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": transactions})
}

// Struct khusus untuk membalas data KPI
type TechnicianKPI struct {
	Name           string `json:"name"`
	TotalCompleted int    `json:"total_completed"`
	ActiveTasks    int    `json:"active_tasks"`
}

// Menghitung performa masing-masing teknisi
func getKPI(c *gin.Context) {
	var kpiData []TechnicianKPI

	// Query Raw SQL untuk menghitung tiket Selesai dan tiket Aktif per teknisi
	query := `
		SELECT 
			technician_name as name,
			COUNT(CASE WHEN status IN ('DONE', 'COMPLETED') THEN 1 END) as total_completed,
			COUNT(CASE WHEN status IN ('WAITING', 'IN_PROGRESS') THEN 1 END) as active_tasks
		FROM service_tickets
		WHERE technician_name != 'Belum Ditugaskan'
		GROUP BY technician_name
		ORDER BY total_completed DESC
	`

	// Eksekusi query
	if err := DB.Raw(query).Scan(&kpiData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": kpiData})
}

// --- STRUCT DAN FUNGSI UNTUK CRM ---
type CustomerCRM struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	TotalService int    `json:"total_service"`
}

func getCustomers(c *gin.Context) {
	var customers []CustomerCRM

	// Query ini menghitung berapa kali pelanggan tersebut melakukan servis
	query := `
		SELECT c.id, c.name, c.phone, c.address, COUNT(t.id) as total_service
		FROM customers c
		LEFT JOIN service_tickets t ON c.id = t.customer_id
		GROUP BY c.id, c.name, c.phone, c.address
		ORDER BY total_service DESC
	`
	if err := DB.Raw(query).Scan(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": customers})
}

// --- STRUCT DAN FUNGSI UNTUK MASTER HARGA ---
type UpdatePriceRequest struct {
	Price float64 `json:"price"`
}

func updateSparepartPrice(c *gin.Context) {
	id := c.Param("id")
	var req UpdatePriceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Hanya mengupdate kolom "price" pada tabel spareparts
	if err := DB.Model(&Sparepart{}).Where("id = ?", id).Update("price", req.Price).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update harga: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Harga berhasil diperbarui"})
}
