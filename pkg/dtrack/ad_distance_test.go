package dtrack

import (
	"context"
	"testing"

	"github.com/ipfs/go-cid"
	"github.com/ipld/go-ipld-prime"
	cidlink "github.com/ipld/go-ipld-prime/linking/cid"
	"github.com/ipld/go-ipld-prime/storage/memstore"
	"github.com/ipni/go-libipni/dagsync/ipnisync"
	"github.com/ipni/go-libipni/ingest/schema"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestAdDistanceUnlimitedDepthLimit(t *testing.T) {
	ctx := context.Background()

	pubHost, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	if err != nil {
		t.Fatal(err)
	}
	defer pubHost.Close()

	store := &memstore.Store{}
	lsys := cidlink.DefaultLinkSystem()
	lsys.SetReadStorage(store)
	lsys.SetWriteStorage(store)

	pub, err := ipnisync.NewPublisher(lsys, pubHost.Peerstore().PrivKey(pubHost.ID()), ipnisync.WithStreamHost(pubHost))
	if err != nil {
		t.Fatal(err)
	}
	defer pub.Close()

	// Build a 2-ad chain: ad1 -> ad2.
	ad1 := schema.Advertisement{
		Provider: pubHost.ID().String(),
		Entries:  schema.NoEntries,
	}
	n1, err := ad1.ToNode()
	if err != nil {
		t.Fatal(err)
	}
	l1, err := lsys.Store(ipld.LinkContext{Ctx: ctx}, schema.Linkproto, n1)
	if err != nil {
		t.Fatal(err)
	}
	ad2 := schema.Advertisement{
		PreviousID: l1,
		Provider:   pubHost.ID().String(),
		Entries:    schema.NoEntries,
	}
	n2, err := ad2.ToNode()
	if err != nil {
		t.Fatal(err)
	}
	l2, err := lsys.Store(ipld.LinkContext{Ctx: ctx}, schema.Linkproto, n2)
	if err != nil {
		t.Fatal(err)
	}
	c1 := l1.(cidlink.Link).Cid
	c2 := l2.(cidlink.Link).Cid
	pub.SetRoot(c2)

	// DepthLimit 0 means unlimited; distance between c1 and c2 must be 1, not -1.
	adDist, err := NewAdDistance(WithDepthLimit(0))
	if err != nil {
		t.Fatal(err)
	}
	defer adDist.Close()

	pubInfo := peer.AddrInfo{ID: pubHost.ID(), Addrs: pubHost.Addrs()}
	dist, head, err := adDist.Get(ctx, pubInfo, c1, cid.Undef)
	if err != nil {
		t.Fatal(err)
	}
	if head != c2 {
		t.Fatalf("expected head %s, got %s", c2, head)
	}
	if dist != 1 {
		t.Fatalf("expected distance 1 with unlimited depthLimit=0, got %d", dist)
	}

}
