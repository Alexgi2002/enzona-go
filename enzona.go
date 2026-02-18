package enzona

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/AlexGI2002/enzona-go/constants"
	enzonaerrors "github.com/AlexGI2002/enzona-go/errors"
	"github.com/AlexGI2002/enzona-go/models"
)

type Enzona struct {
	merchant *MerchantInfo
}

func NewEnzona(m *MerchantInfo) *Enzona {
	return &Enzona{merchant: m}
}

func (e *Enzona) authHeader() (string, error) {
	tok, err := e.merchant.GetToken()
	if err != nil {
		return "", enzonaerrors.Wrap(err, "getting token")
	}
	return "Bearer " + tok, nil
}

func (e *Enzona) CreatePayment(req *models.PaymentRequest) (*models.Payment, error) {
	body, err := req.ToJSON()
	if err != nil {
		return nil, enzonaerrors.Wrap(err, "serialize request")
	}

	auth, err := e.authHeader()
	if err != nil {
		return nil, err
	}

	reqHTTP, err := http.NewRequest("POST", constants.APIHost()+constants.PaymentPath, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	reqHTTP.Header.Set("Content-Type", "application/json")
	reqHTTP.Header.Set("Authorization", auth)

	resp, err := e.merchant.httpClient().Do(reqHTTP)
	if err != nil {
		return nil, enzonaerrors.Wrap(err, "http request")
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		return nil, fmt.Errorf("create payment failed: %d %s", resp.StatusCode, string(b))
	}
	var p models.Payment
	if err := p.FromJSON(b); err != nil {
		return nil, err
	}
	return &p, nil
}

func (e *Enzona) GetPayment(uuid string) (*models.Payment, error) {
	auth, err := e.authHeader()
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s%s/%s", constants.APIHost(), constants.PaymentPath, uuid)
	reqHTTP, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	reqHTTP.Header.Set("Authorization", auth)
	resp, err := e.merchant.httpClient().Do(reqHTTP)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("get payment failed: %d %s", resp.StatusCode, string(b))
	}
	var p models.Payment
	if err := p.FromJSON(b); err != nil {
		return nil, err
	}
	return &p, nil
}

func (e *Enzona) postAction(uuid, action string) (bool, error) {
	auth, err := e.authHeader()
	if err != nil {
		return false, err
	}
	url := fmt.Sprintf("%s%s/%s/%s", constants.APIHost(), constants.PaymentPath, uuid, action)
	reqHTTP, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return false, err
	}
	reqHTTP.Header.Set("Authorization", auth)
	resp, err := e.merchant.httpClient().Do(reqHTTP)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		return true, nil
	}
	b, _ := io.ReadAll(resp.Body)
	return false, fmt.Errorf("action %s failed: %d %s", action, resp.StatusCode, string(b))
}

func (e *Enzona) CompletePayment(uuid string) (bool, error) {
	return e.postAction(uuid, "complete")
}

func (e *Enzona) CancelPayment(uuid string) (bool, error) {
	return e.postAction(uuid, "cancel")
}
