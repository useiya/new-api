package controller

import (
	"errors"
	"net/http"
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type testBillingSettler struct{}

func (testBillingSettler) Settle(int) error         { return nil }
func (testBillingSettler) Refund(*gin.Context)      {}
func (testBillingSettler) NeedsRefund() bool        { return false }
func (testBillingSettler) GetPreConsumedQuota() int { return 0 }
func (testBillingSettler) Reserve(int) error        { return nil }

func TestShouldFallbackBillRelayErrorRequiresUpstreamDispatch(t *testing.T) {
	apiErr := types.NewError(errors.New("local"), types.ErrorCodeInvalidRequest)
	info := &relaycommon.RelayInfo{Billing: testBillingSettler{}}

	require.False(t, shouldFallbackBillRelayError(apiErr, info))
}

func TestShouldFallbackBillRelayErrorForAmbiguousUpstreamFailure(t *testing.T) {
	apiErr := types.NewErrorWithStatusCode(errors.New("timeout"), types.ErrorCodeDoRequestFailed, http.StatusGatewayTimeout)
	info := &relaycommon.RelayInfo{Billing: testBillingSettler{}, UpstreamDispatched: true}

	require.True(t, shouldFallbackBillRelayError(apiErr, info))
}

func TestShouldFallbackBillRelayErrorForPartialStream(t *testing.T) {
	apiErr := types.NewErrorWithStatusCode(errors.New("broken stream"), types.ErrorCodeBadResponse, http.StatusBadRequest)
	info := &relaycommon.RelayInfo{Billing: testBillingSettler{}, UpstreamDispatched: true, ReceivedResponseCount: 1}

	require.True(t, shouldFallbackBillRelayError(apiErr, info))
}

func TestShouldFallbackBillRelayErrorDoesNotFallbackForUpstreamClientError(t *testing.T) {
	apiErr := types.NewErrorWithStatusCode(errors.New("bad request"), types.ErrorCodeBadResponseStatusCode, http.StatusBadRequest)
	info := &relaycommon.RelayInfo{Billing: testBillingSettler{}, UpstreamDispatched: true, UpstreamFirstByte: true}

	require.False(t, shouldFallbackBillRelayError(apiErr, info))
}
