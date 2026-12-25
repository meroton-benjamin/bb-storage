package capabilities

import (
	"context"

	remoteexecution "github.com/bazelbuild/remote-apis/build/bazel/remote/execution/v2"
	"github.com/buildbarn/bb-storage/pkg/digest"

	"google.golang.org/protobuf/proto"
)

type staticDecoratingProvider struct {
	base               Provider
	staticCapabilities *remoteexecution.ServerCapabilities
}

// NewStaticDecoratingProvider adds static capabilities to the services
// reported by the underlying provider without modifying its return code.
// As with NewMergingProvider, the fields should not overlap, except for
// API versions, whose ranges are intersected.
func NewStaticDecoratingProvider(base Provider, staticCapabilities *remoteexecution.ServerCapabilities) Provider {
	return &staticDecoratingProvider{
		base:               base,
		staticCapabilities: staticCapabilities,
	}
}

func (p *staticDecoratingProvider) GetCapabilities(ctx context.Context, instanceName digest.InstanceName) (*remoteexecution.ServerCapabilities, error) {
	caps, err := p.base.GetCapabilities(ctx, instanceName)
	if err != nil {
		return nil, err
	}

	// The underlying provider may share its response between callers.
	caps = proto.CloneOf(caps)
	if caps.CacheCapabilities != nil && p.staticCapabilities.CacheCapabilities != nil {
		proto.Merge(caps.CacheCapabilities, p.staticCapabilities.CacheCapabilities)
	}
	if caps.ExecutionCapabilities != nil && p.staticCapabilities.ExecutionCapabilities != nil {
		proto.Merge(caps.ExecutionCapabilities, p.staticCapabilities.ExecutionCapabilities)
	}
	mergeAPIVersions(caps, p.staticCapabilities)
	return caps, nil
}
