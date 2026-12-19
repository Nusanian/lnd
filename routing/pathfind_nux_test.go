package routing

import (
	"testing"

	"github.com/btcsuite/btcd/btcutil/v2"
	"github.com/lightningnetwork/lnd/lnwire"
	"github.com/stretchr/testify/require"
)

// TestFakeHopHintCapacityNusacoin pins the assumed hop-hint capacity to
// 5,000 NUX. Upstream's 10 BTC assumption equals 10 NUX on Nusacoin and
// made every larger payment through a private hop hint (ELNUX hold-SCID
// and JIT invoices) split into sub-10-NUX MPP shards that could not
// complete within the default part limit.
func TestFakeHopHintCapacityNusacoin(t *testing.T) {
	require.Equal(t,
		btcutil.Amount(5000*btcutil.SatoshiPerBitcoin),
		fakeHopHintCapacity,
	)

	// A 367.5 NUX payment must have non-zero routing probability over a
	// hop hint, i.e. it must fit in a single HTLC instead of being
	// halved into shards below the old 10 NUX assumption.
	estimator, err := NewBimodalEstimator(DefaultBimodalConfig())
	require.NoError(t, err)

	amt := lnwire.MilliSatoshi(367_500_000_000) // 367.5 NUX in msat.
	capacityMsat := lnwire.NewMSatFromSatoshis(fakeHopHintCapacity)
	prob, err := estimator.probabilityFormula(capacityMsat, 0, 0, amt)
	require.NoError(t, err)
	require.Greater(t, prob, 0.0)
}
