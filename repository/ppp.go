package repository

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Cepat-Kilat-Teknologi/go-routeros/rest"
	"github.com/gofiber/fiber/v2"
	"github.com/sumitroajiprabowo/routerosv7-service/request"
)

// PPPSecretRepository is a contract about something that this repository can do
type PPPSecretRepository interface {
	GetDataByRemoteAddress(ctx *fiber.Ctx, ipAddr, username, password, remoteAddress string) (
		map[string]interface{}, error,
	) // Get data by remote address from router os v7 device
	AddPPPSecret(ctx *fiber.Ctx, request request.CreatePPPoERequest) (
		map[string]interface{}, error,
	) // Add PPP Secret to router os v7 device
	DeletePPPSecret(
		ctx *fiber.Ctx, id string, request request.DeletePPPoERequest,
	) error // Delete PPP Secret from router os v7 device
}

// pppSecretRepository is a struct that represents the PPPSecretRepository contract
type pppSecretRepository struct{}

// NewPPPSecretRepository is a constructor to create a new PPPSecretRepository instance
func NewPPPSecretRepository() PPPSecretRepository {
	return &pppSecretRepository{}
}

func (p *pppSecretRepository) GetDataByRemoteAddress(ctx *fiber.Ctx, ipAddr, username, password, remoteAddress string) (
	map[string]interface{}, error,
) {
	// Get the PPP secrets with this remote address from the router.
	data, err := rest.NewClient(ipAddr, username, password).Print(ctx.Context(), "ppp/secret",
		rest.WithFilter(map[string]string{"remote-address": remoteAddress}),
	)
	if err != nil {
		return nil, err
	}

	// The router returns a list of matching secrets.
	response, ok := data.([]interface{})
	if !ok || len(response) == 0 {
		return nil, errors.New("failed to get data")
	}

	// Return the first match.
	secret, ok := response[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response format: %v", response[0])
	}
	return secret, nil
}

// AddPPPSecret is a function to add PPP Secret to router os v7 device
func (p *pppSecretRepository) AddPPPSecret(
	ctx *fiber.Ctx, request request.CreatePPPoERequest,
) (map[string]interface{}, error) {

	// Build the JSON payload. json.Marshal escapes quotes and other special
	// characters in the values.
	payload, err := json.Marshal(map[string]string{
		"name":           request.UsernamePPoE,
		"password":       request.PasswordPPPoE,
		"profile":        request.ProfilePPPoE,
		"remote-address": request.RemoteAddressPPPoE,
		"service":        "pppoe",
	})
	if err != nil {
		return nil, err
	}

	// Command to add ppp secret
	cmd := "ppp/secret"

	// Add the PPP secret through the REST API.
	data, err := rest.NewClient(request.RouterIpAddr, request.RouterUsername, request.RouterPassword).
		Add(ctx.Context(), cmd, payload)
	if err != nil {
		return nil, err
	}

	// Type asserts the response to map[string]interface{} since that's what's expected
	response, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("unexpected response format: %v", data) // Return error message
	}

	// If response length is 0 then return error message
	return response, nil
}

func (p *pppSecretRepository) DeletePPPSecret(ctx *fiber.Ctx, id string, request request.DeletePPPoERequest) error {

	// Create a new DeleteRequest using the constructor and set the id
	cmd := fmt.Sprintf("ppp/secret/%s", id)

	// Create a new DeleteRequest using the constructor
	_, err := rest.NewClient(request.RouterIpAddr, request.RouterUsername, request.RouterPassword).
		Remove(ctx.Context(), cmd)
	return err
}
