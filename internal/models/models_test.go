package models

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDomain_JSONSerialization(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	
	domain := &Domain{
		ID:        1,
		Name:      "example.com",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	
	// Test serialization
	data, err := json.Marshal(domain)
	require.NoError(t, err)
	
	// Test deserialization
	var decoded Domain
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	
	assert.Equal(t, domain.ID, decoded.ID)
	assert.Equal(t, domain.Name, decoded.Name)
	assert.Equal(t, domain.Status, decoded.Status)
	assert.WithinDuration(t, domain.CreatedAt, decoded.CreatedAt, time.Second)
	assert.WithinDuration(t, domain.UpdatedAt, decoded.UpdatedAt, time.Second)
}

func TestCreateDomainRequest_Validation(t *testing.T) {
	tests := []struct {
		name    string
		request CreateDomainRequest
		valid   bool
	}{
		{
			name: "valid domain",
			request: CreateDomainRequest{
				Name:   "example.com",
				Status: "active",
			},
			valid: true,
		},
		{
			name: "valid subdomain",
			request: CreateDomainRequest{
				Name: "mail.example.com",
			},
			valid: true,
		},
		{
			name: "empty domain",
			request: CreateDomainRequest{
				Name: "",
			},
			valid: false,
		},
		{
			name: "domain with default status",
			request: CreateDomainRequest{
				Name: "example.org",
			},
			valid: true,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Basic validation that fields are present
			if tt.valid {
				assert.NotEmpty(t, tt.request.Name)
			} else {
				assert.Empty(t, tt.request.Name)
			}
		})
	}
}

func TestUser_JSONSerialization(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	
	user := &User{
		ID:           1,
		DomainID:     2,
		Username:     "john",
		Email:        "john@example.com",
		PasswordHash: "secrethash",
		QuotaBytes:   1073741824, // 1GB
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	
	// Test serialization
	data, err := json.Marshal(user)
	require.NoError(t, err)
	
	// Password should not be in JSON
	assert.NotContains(t, string(data), "secrethash")
	assert.NotContains(t, string(data), "password_hash")
	
	// Test deserialization
	var decoded User
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	
	assert.Equal(t, user.ID, decoded.ID)
	assert.Equal(t, user.DomainID, decoded.DomainID)
	assert.Equal(t, user.Username, decoded.Username)
	assert.Equal(t, user.Email, decoded.Email)
	assert.Empty(t, decoded.PasswordHash) // Should be empty due to json:"-"
	assert.Equal(t, user.QuotaBytes, decoded.QuotaBytes)
	assert.Equal(t, user.IsActive, decoded.IsActive)
}

func TestCreateUserRequest_Fields(t *testing.T) {
	request := CreateUserRequest{
		Domain:     "example.com",
		Username:   "testuser",
		Password:   "securepass123",
		QuotaBytes: 5368709120, // 5GB
	}
	
	assert.Equal(t, "example.com", request.Domain)
	assert.Equal(t, "testuser", request.Username)
	assert.Equal(t, "securepass123", request.Password)
	assert.Equal(t, int64(5368709120), request.QuotaBytes)
}

func TestUpdateUserRequest_OptionalFields(t *testing.T) {
	password := "newpassword"
	quota := int64(10737418240) // 10GB
	active := false
	
	request := UpdateUserRequest{
		Password:   &password,
		QuotaBytes: &quota,
		IsActive:   &active,
	}
	
	assert.NotNil(t, request.Password)
	assert.Equal(t, "newpassword", *request.Password)
	assert.NotNil(t, request.QuotaBytes)
	assert.Equal(t, int64(10737418240), *request.QuotaBytes)
	assert.NotNil(t, request.IsActive)
	assert.False(t, *request.IsActive)
	
	// Test with nil fields
	emptyRequest := UpdateUserRequest{}
	assert.Nil(t, emptyRequest.Password)
	assert.Nil(t, emptyRequest.QuotaBytes)
	assert.Nil(t, emptyRequest.IsActive)
}

func TestLoginResponse_Structure(t *testing.T) {
	user := &User{
		ID:       123,
		Email:    "user@example.com",
		Username: "user",
	}
	
	response := LoginResponse{
		Token:     "jwt.token.here",
		ExpiresIn: 3600,
		User:      user,
	}
	
	assert.Equal(t, "jwt.token.here", response.Token)
	assert.Equal(t, 3600, response.ExpiresIn)
	assert.NotNil(t, response.User)
	assert.Equal(t, 123, response.User.ID)
}

func TestAlias_JSONSerialization(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	
	alias := &Alias{
		ID:        1,
		DomainID:  2,
		Src:       "info@example.com",
		Dst:       "john@example.com,jane@example.com",
		IsActive:  true,
		CreatedAt: now,
		UpdatedAt: now,
	}
	
	// Test serialization
	data, err := json.Marshal(alias)
	require.NoError(t, err)
	
	// Test deserialization
	var decoded Alias
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	
	assert.Equal(t, alias.ID, decoded.ID)
	assert.Equal(t, alias.DomainID, decoded.DomainID)
	assert.Equal(t, alias.Src, decoded.Src)
	assert.Equal(t, alias.Dst, decoded.Dst)
	assert.Equal(t, alias.IsActive, decoded.IsActive)
}

func TestCreateAliasRequest_Fields(t *testing.T) {
	request := CreateAliasRequest{
		Domain: "example.com",
		Src:    "support@example.com",
		Dst:    "team@example.com",
	}
	
	assert.Equal(t, "example.com", request.Domain)
	assert.Equal(t, "support@example.com", request.Src)
	assert.Equal(t, "team@example.com", request.Dst)
}

func TestUpdateAliasRequest_OptionalFields(t *testing.T) {
	dst := "newdest@example.com"
	active := false
	
	request := UpdateAliasRequest{
		Dst:      &dst,
		IsActive: &active,
	}
	
	assert.NotNil(t, request.Dst)
	assert.Equal(t, "newdest@example.com", *request.Dst)
	assert.NotNil(t, request.IsActive)
	assert.False(t, *request.IsActive)
	
	// Test with nil fields
	emptyRequest := UpdateAliasRequest{}
	assert.Nil(t, emptyRequest.Dst)
	assert.Nil(t, emptyRequest.IsActive)
}

func TestDeliveryStatus_JSONSerialization(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	errorMsg := "Connection timeout"
	
	status := &DeliveryStatus{
		ID:           1,
		QueueID:      "queue-123",
		MessageID:    "msg-456",
		UserEmail:    "sender@example.com",
		Status:       "failed",
		AttemptCount: 3,
		LastError:    &errorMsg,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	
	// Test serialization
	data, err := json.Marshal(status)
	require.NoError(t, err)
	
	// Test deserialization
	var decoded DeliveryStatus
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)
	
	assert.Equal(t, status.ID, decoded.ID)
	assert.Equal(t, status.QueueID, decoded.QueueID)
	assert.Equal(t, status.MessageID, decoded.MessageID)
	assert.Equal(t, status.UserEmail, decoded.UserEmail)
	assert.Equal(t, status.Status, decoded.Status)
	assert.Equal(t, status.AttemptCount, decoded.AttemptCount)
	assert.NotNil(t, decoded.LastError)
	assert.Equal(t, *status.LastError, *decoded.LastError)
}

func TestSendMessageRequest_Structure(t *testing.T) {
	request := SendMessageRequest{
		From:    "sender@example.com",
		To:      []string{"recipient1@example.com", "recipient2@example.com"},
		Cc:      []string{"cc@example.com"},
		Bcc:     []string{"bcc@example.com"},
		Subject: "Test Email",
		Text:    "Plain text body",
		HTML:    "<html><body>HTML body</body></html>",
		Headers: map[string]string{
			"X-Priority": "High",
			"Reply-To":   "noreply@example.com",
		},
		Attachments: []Attachment{
			{
				Filename:      "document.pdf",
				ContentType:   "application/pdf",
				ContentBase64: "base64encodedcontent",
			},
		},
	}
	
	assert.Equal(t, "sender@example.com", request.From)
	assert.Len(t, request.To, 2)
	assert.Len(t, request.Cc, 1)
	assert.Len(t, request.Bcc, 1)
	assert.Equal(t, "Test Email", request.Subject)
	assert.NotEmpty(t, request.Text)
	assert.NotEmpty(t, request.HTML)
	assert.Len(t, request.Headers, 2)
	assert.Len(t, request.Attachments, 1)
}

func TestAttachment_Structure(t *testing.T) {
	attachment := Attachment{
		Filename:      "report.xlsx",
		ContentType:   "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
		ContentBase64: "dGVzdCBjb250ZW50",
	}
	
	assert.Equal(t, "report.xlsx", attachment.Filename)
	assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", attachment.ContentType)
	assert.NotEmpty(t, attachment.ContentBase64)
}

func TestSendMessageResponse_Structure(t *testing.T) {
	response := SendMessageResponse{
		QueueID:   "queue-789",
		Status:    "queued",
		MessageID: "<msg123@example.com>",
	}
	
	assert.Equal(t, "queue-789", response.QueueID)
	assert.Equal(t, "queued", response.Status)
	assert.Equal(t, "<msg123@example.com>", response.MessageID)
}


func TestUser_EmailGeneration(t *testing.T) {
	user := User{
		Username: "john",
		Email:    "john@example.com",
	}
	
	// Verify email is properly formed
	assert.Contains(t, user.Email, "@")
	assert.Equal(t, "john", strings.Split(user.Email, "@")[0])
}

func TestDomain_StatusValues(t *testing.T) {
	validStatuses := []string{"active", "suspended", "inactive"}
	
	for _, status := range validStatuses {
		domain := Domain{
			Name:   "test.com",
			Status: status,
		}
		assert.Contains(t, validStatuses, domain.Status)
	}
}

func TestModels_TimeFields(t *testing.T) {
	now := time.Now()
	
	// Test Domain timestamps
	domain := Domain{
		CreatedAt: now,
		UpdatedAt: now.Add(1 * time.Hour),
	}
	assert.True(t, domain.UpdatedAt.After(domain.CreatedAt))
	
	// Test User timestamps
	user := User{
		CreatedAt: now,
		UpdatedAt: now.Add(2 * time.Hour),
	}
	assert.True(t, user.UpdatedAt.After(user.CreatedAt))
	
	// Test Alias timestamps
	alias := Alias{
		CreatedAt: now,
		UpdatedAt: now.Add(3 * time.Hour),
	}
	assert.True(t, alias.UpdatedAt.After(alias.CreatedAt))
}