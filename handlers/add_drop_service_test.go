package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/nplatte/server-manager-host/caller"
	"github.com/nplatte/server-manager-host/stores"
	"github.com/nplatte/server-manager-host/testhelpers"
)

func TestAddDropServiceHandlerGET(t *testing.T) {
	testCases := []struct {
		URL string
	}{
		{"/drop/service"},
		{"/add/service"},
	}
	handler := NewAddDropServiceHandler(stores.NewMockServiceStore(), caller.NewMockCaller())
	for _, tc := range testCases {
		t.Run("Test GET returns status 200", func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, tc.URL, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			testhelpers.AssertEqual(t, http.StatusOK, response.Code)
		})
	}

}

func TestAddDropServiceHandlerPOST(t *testing.T) {
	testCases := []struct {
		name          string
		url           string
		formData      []string
		changeInCount int
		statusCode    int
		location      string
	}{
		{
			"Test Handler takes post and drops existing service",
			"/drop/service",
			[]string{"Old Service"},
			-1, http.StatusSeeOther, "/home",
		},
		{
			"Test handler errors when missing name",
			"/drop/service",
			[]string{""},
			0, http.StatusUnprocessableEntity, "",
		},
		{
			"Test Handler takes post and adds existing service",
			"/add/service",
			[]string{"New Service"},
			1, http.StatusSeeOther, "/home",
		},
		{
			"Test handler errors when missing name",
			"/add/service",
			[]string{""},
			0, http.StatusUnprocessableEntity, "",
		},
	}
	testCaller := caller.NewMockCaller()
	for _, tc := range testCases {
		store := stores.NewMockServiceStore()
		store.AddService("Old Service")
		handler := NewAddDropServiceHandler(store, testCaller)
		t.Run(tc.name, func(t *testing.T) {
			startCount := len(store.GetServices())
			form := url.Values{}
			form.Set("name", tc.formData[0])

			request := httptest.NewRequest(http.MethodPost, tc.url, strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			testhelpers.AssertEqual(t, tc.statusCode, response.Code)
			testhelpers.AssertEqual(t, response.Header().Get("Location"), tc.location)
			testhelpers.AssertEqual(t, startCount+tc.changeInCount, len(store.GetServices()))
		})
	}
}

func TestAddServiceHandlerCaller(t *testing.T) {
	testCases := []struct {
		name                  string
		url                   string
		formData              []string
		expectedServiceChange int
		expectecStatusCode    int
		redirectLocation      string
		cString               string
		cError                error
	}{
		{
			"Test Caller returns Success", "/add/service",
			[]string{"New Service"}, 1, http.StatusSeeOther,
			"/home", "", nil,
		},
		{
			"Test Caller Can't Reach Device", "/add/service",
			[]string{"New Service"}, 0, http.StatusOK, "",
			"", caller.ErrUnreacable,
		},
		{
			"Test Caller got ConnRefused", "/add/service",
			[]string{"New Service"}, 0, http.StatusOK, "",
			"", caller.ErrRefused,
		},
		{
			"Test ServiceNotFound", "/add/service",
			[]string{"New Service"}, 0, http.StatusOK, "",
			"", caller.ErrServiceNotFound,
		},
		{
			"Test Service Restricted", "/add/service",
			[]string{"New Service"}, 0, http.StatusOK, "",
			"", caller.ErrServiceRestricted,
		},
	}
	testCaller := caller.NewMockCaller()
	for _, tc := range testCases {
		store := stores.NewMockServiceStore()
		handler := NewAddDropServiceHandler(store, testCaller)
		testCaller.SetReturnString(tc.cString)
		testCaller.SetReturnError(tc.cError)
		t.Run(tc.name, func(t *testing.T) {
			startCount := len(store.GetServices())
			form := url.Values{}
			form.Set("name", "Service Name")

			request := httptest.NewRequest(http.MethodPost, "/add/service", strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			testhelpers.AssertEqual(t, tc.expectecStatusCode, response.Code)
			testhelpers.AssertEqual(t, response.Header().Get("Location"), tc.redirectLocation)
			testhelpers.AssertEqual(t, startCount+tc.expectedServiceChange, len(store.GetServices()))
		})
	}
}

func TestDropServiceHandlerCaller(t *testing.T) {
	testCases := []struct {
		name                  string
		url                   string
		formData              []string
		expectedServiceChange int
		expectecStatusCode    int
		redirectLocation      string
		cString               string
		cError                error
	}{
		{
			"Test Caller returns Success", "/drop/service",
			[]string{"Old Service"}, -1, http.StatusSeeOther,
			"/home", "", nil,
		},
		{
			"Test Caller Can't Reach Device", "/drop/service",
			[]string{"Old Service"}, 0, http.StatusOK, "",
			"", caller.ErrUnreacable,
		},
		{
			"Test Caller got ConnRefused", "/drop/service",
			[]string{"Old Service"}, 0, http.StatusOK, "",
			"", caller.ErrRefused,
		},
		{
			"Test ServiceNotFound", "/drop/service",
			[]string{"Old Service"}, 0, http.StatusOK, "",
			"", caller.ErrServiceNotFound,
		},
		{
			"Test Service Restricted", "/drop/service",
			[]string{"Old Service"}, 0, http.StatusOK, "",
			"", caller.ErrServiceRestricted,
		},
	}
	testCaller := caller.NewMockCaller()
	for _, tc := range testCases {
		store := stores.NewMockServiceStore()
		store.AddService("Old Service")
		handler := NewAddDropServiceHandler(store, testCaller)
		testCaller.SetReturnString(tc.cString)
		testCaller.SetReturnError(tc.cError)
		t.Run(tc.name, func(t *testing.T) {
			startCount := len(store.GetServices())
			form := url.Values{}
			form.Set("name", tc.formData[0])

			request := httptest.NewRequest(http.MethodPost, tc.url, strings.NewReader(form.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			testhelpers.AssertEqual(t, tc.expectecStatusCode, response.Code)
			testhelpers.AssertEqual(t, response.Header().Get("Location"), tc.redirectLocation)
			testhelpers.AssertEqual(t, startCount+tc.expectedServiceChange, len(store.GetServices()))
		})
	}
}
