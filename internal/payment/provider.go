package payment

import "context"

type PaymentRequest struct {
	OrderNumber string
	Amount      float64
	Customer    string
}

type PaymentInstruction struct {
	ProviderName string `json:"provider_name"`
	AccountInfo  string `json:"account_info"`
	Reference    string `json:"reference"`
	Amount       float64 `json:"amount"`
}

// PaymentProvider memudahkan penambahan payment gateway (Midtrans/Xendit) di Fase 5
// tanpa mengubah alur pemesanan.
type PaymentProvider interface {
	CreatePayment(ctx context.Context, req PaymentRequest) (*PaymentInstruction, error)
}

type ManualTransferProvider struct {
	BankInfo string
}

func (m *ManualTransferProvider) CreatePayment(_ context.Context, req PaymentRequest) (*PaymentInstruction, error) {
	info := m.BankInfo
	if info == "" {
		info = "BCA 1234567890 a.n. PT Simulasi Dus Indonesia"
	}
	return &PaymentInstruction{
		ProviderName: "Transfer Bank Manual",
		AccountInfo:  info,
		Reference:    req.OrderNumber,
		Amount:       req.Amount,
	}, nil
}

type MidtransProvider struct {
	ServerKey string
}

func (m *MidtransProvider) CreatePayment(_ context.Context, req PaymentRequest) (*PaymentInstruction, error) {
	return &PaymentInstruction{
		ProviderName: "Midtrans Payment Gateway",
		AccountInfo:  "VA / QRIS Otomatis (" + req.OrderNumber + ")",
		Reference:    req.OrderNumber,
		Amount:       req.Amount,
	}, nil
}
