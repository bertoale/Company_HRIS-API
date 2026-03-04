// iam_client.go
package employee

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type IAMClient interface {
	GetUserByID(userID uint) (*UserDTO, error)
}

type iamClient struct {
	baseURL string
	client  *http.Client
}

func NewIAMClient(baseURL string) IAMClient {
	return &iamClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *iamClient) GetUserByID(userID uint) (*UserDTO, error) {
	url := fmt.Sprintf("%s/users/%d", c.baseURL, userID)

	resp, err := c.client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("iam error: %s", resp.Status)
	}

	var user UserDTO
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}

	return &user, nil
}