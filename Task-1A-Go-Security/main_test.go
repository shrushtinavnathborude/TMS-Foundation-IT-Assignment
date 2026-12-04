package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthorizedDownload(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v4/files/file1", nil)
	req.Header.Set("Authorization", "Bearer token-user1")

	rec := httptest.NewRecorder()
	downloadFile(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}

}

func TestUnauthorizedDownload(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v4/files/file1", nil)
	req.Header.Set("Authorization", "Bearer token-user2")

	rec := httptest.NewRecorder()
	downloadFile(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("Expected 403, got %d", rec.Code)
	}

}

func TestInvalidToken(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/v4/files/file1", nil)

	rec := httptest.NewRecorder()
	downloadFile(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected 401, got %d", rec.Code)
	}

}

func TestSafeFilename(t *testing.T) {
	if !safeFilename("sample.txt") {
		t.Error("Valid filename rejected")
	}

	if safeFilename("../secret.txt") {
		t.Error("Unsafe filename accepted")
	}

	if safeFilename("") {
		t.Error("Empty filename accepted")
	}

}
