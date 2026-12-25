package capabilities_test

import (
	"context"
	"testing"

	remoteexecution "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/bazelbuild/remote-apis/build/bazel/semver"
	"github.com/buildbarn/bb-storage/internal/mock"
	"github.com/buildbarn/bb-storage/pkg/capabilities"
	"github.com/buildbarn/bb-storage/pkg/digest"
	"github.com/buildbarn/bb-storage/pkg/testutil"
	"github.com/buildbarn/bb-storage/pkg/util"
	"github.com/stretchr/testify/require"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.uber.org/mock/gomock"
)

func TestStaticDecoratingProvider(t *testing.T) {
	ctrl, ctx := gomock.WithContext(context.Background(), t)
	base := mock.NewMockCapabilitiesProvider(ctrl)
	provider := capabilities.NewStaticDecoratingProvider(base, &remoteexecution.ServerCapabilities{
		CacheCapabilities: &remoteexecution.CacheCapabilities{
			SupportedCompressors: []remoteexecution.Compressor_Value{remoteexecution.Compressor_ZSTD},
		},
		ExecutionCapabilities: &remoteexecution.ExecutionCapabilities{ExecEnabled: true},
		LowApiVersion:         &semver.SemVer{Major: 2, Minor: 2},
		HighApiVersion:        &semver.SemVer{Major: 2, Minor: 12},
	})
	instanceName := util.Must(digest.NewInstanceName("example"))

	t.Run("PermissionDenied", func(t *testing.T) {
		denied := status.Error(codes.PermissionDenied, "Access denied")
		base.EXPECT().GetCapabilities(ctx, instanceName).Return(nil, denied)

		_, err := provider.GetCapabilities(ctx, instanceName)
		testutil.RequireEqualStatus(t, denied, err)
	})

	t.Run("CacheOnly", func(t *testing.T) {
		shared := &remoteexecution.ServerCapabilities{
			CacheCapabilities: &remoteexecution.CacheCapabilities{
				DigestFunctions: digest.SupportedDigestFunctions,
			},
			LowApiVersion:  &semver.SemVer{Major: 2, Minor: 1},
			HighApiVersion: &semver.SemVer{Major: 2, Minor: 10},
		}
		base.EXPECT().GetCapabilities(ctx, instanceName).Return(shared, nil)

		caps, err := provider.GetCapabilities(ctx, instanceName)
		require.NoError(t, err)
		testutil.RequireEqualProto(t, &remoteexecution.ServerCapabilities{
			CacheCapabilities: &remoteexecution.CacheCapabilities{
				DigestFunctions:      digest.SupportedDigestFunctions,
				SupportedCompressors: []remoteexecution.Compressor_Value{remoteexecution.Compressor_ZSTD},
			},
			LowApiVersion:  &semver.SemVer{Major: 2, Minor: 2},
			HighApiVersion: &semver.SemVer{Major: 2, Minor: 10},
		}, caps)
		require.Empty(t, shared.CacheCapabilities.SupportedCompressors)
		require.EqualValues(t, 1, shared.LowApiVersion.Minor)
	})

	t.Run("ExecutionOnly", func(t *testing.T) {
		base.EXPECT().GetCapabilities(ctx, instanceName).Return(&remoteexecution.ServerCapabilities{
			ExecutionCapabilities: &remoteexecution.ExecutionCapabilities{
				DigestFunctions: digest.SupportedDigestFunctions,
			},
			LowApiVersion:  &semver.SemVer{Major: 2, Minor: 3},
			HighApiVersion: &semver.SemVer{Major: 2, Minor: 13},
		}, nil)

		caps, err := provider.GetCapabilities(ctx, instanceName)
		require.NoError(t, err)
		testutil.RequireEqualProto(t, &remoteexecution.ServerCapabilities{
			ExecutionCapabilities: &remoteexecution.ExecutionCapabilities{
				DigestFunctions: digest.SupportedDigestFunctions,
				ExecEnabled:     true,
			},
			LowApiVersion:  &semver.SemVer{Major: 2, Minor: 3},
			HighApiVersion: &semver.SemVer{Major: 2, Minor: 12},
		}, caps)
	})
}
