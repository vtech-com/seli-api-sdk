package api

import (
	"context"
	"net/http"
)

// WaybillParty is a waybill's sender or recipient.
type WaybillParty struct {
	Name    *string `json:"name"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

// Waybill is the GET /api/delivery/{code} reply. Money figures are decimal
// strings or null.
type Waybill struct {
	ID            string       `json:"id"`
	Code          string       `json:"code"`
	OrderCode     string       `json:"orderCode"`
	OutboundID    *string      `json:"outboundId"`
	Direction     string       `json:"direction"`
	Type          string       `json:"type"`
	Status        string       `json:"status"`
	FeePayer      *string      `json:"feePayer"`
	CODAmount     *string      `json:"codAmount"`
	DeclaredValue *string      `json:"declaredValue"`
	EstimatedFee  *string      `json:"estimatedFee"`
	CurrencyCode  string       `json:"currencyCode"`
	Note          *string      `json:"note"`
	Sender        WaybillParty `json:"sender"`
	Recipient     WaybillParty `json:"recipient"`
	CreatedAt     string       `json:"createdAt"`
	UpdatedAt     string       `json:"updatedAt"`
}

// DocumentLink is a short-lived link to a delivery document PDF.
type DocumentLink struct {
	URL       string `json:"url"`
	ExpiresAt string `json:"expiresAt"`
}

// ExtraField is one label/value pair printed on a delivery document.
type ExtraField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// DeliveryDocumentRequest is the optional body of the label and slip POSTs.
// QRValue is accepted by the label only.
type DeliveryDocumentRequest struct {
	ExtraFields []ExtraField `json:"extraFields,omitempty"`
	QRValue     *string      `json:"qrValue,omitempty"`
}

// GetWaybill calls GET /api/delivery/{code}.
func (c *Client) GetWaybill(ctx context.Context, tenant, code string) (*Waybill, error) {
	return doItem[Waybill](ctx, c, http.MethodGet, "/api/delivery/"+seg(code), nil, tenant)
}

// IssueLabel calls POST /api/delivery/{code}/label/100x150. A nil req sends no
// body, which the spec allows.
func (c *Client) IssueLabel(ctx context.Context, tenant, code string, req *DeliveryDocumentRequest) (*DocumentLink, error) {
	return doItem[DocumentLink](ctx, c, http.MethodPost, "/api/delivery/"+seg(code)+"/label/100x150", bodyOrNil(req), tenant)
}

// IssueSlip calls POST /api/delivery/{code}/slip/a4. A nil req sends no body.
func (c *Client) IssueSlip(ctx context.Context, tenant, code string, req *DeliveryDocumentRequest) (*DocumentLink, error) {
	return doItem[DocumentLink](ctx, c, http.MethodPost, "/api/delivery/"+seg(code)+"/slip/a4", bodyOrNil(req), tenant)
}

// bodyOrNil turns a nil *DeliveryDocumentRequest into an untyped nil, so Do
// sends no body rather than the JSON literal null.
func bodyOrNil(req *DeliveryDocumentRequest) any {
	if req == nil {
		return nil
	}
	return req
}
