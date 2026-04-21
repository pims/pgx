package pgconn

import "context"

// ConnectTracer traces the individual steps of connecting to a PostgreSQL server: DNS resolution, TCP dial, TLS
// negotiation, and authentication. It is intended to be used alongside the higher-level pgx.ConnectTracer which
// provides the outer connect span.
//
// The method names are prefixed with "TracePgconn" to avoid collisions with pgx.ConnectTracer, allowing a single
// struct to implement both interfaces.
type ConnectTracer interface {
	// TracePgconnResolve is called before DNS resolution begins.
	TracePgconnResolve(ctx context.Context, data TraceConnectResolveData) context.Context

	// TracePgconnResolveDone is called after DNS resolution is complete.
	TracePgconnResolveDone(ctx context.Context, data TraceConnectResolveDoneData)

	// TracePgconnDial is called before a TCP (or unix socket) connection attempt.
	TracePgconnDial(ctx context.Context, data TraceConnectDialData) context.Context

	// TracePgconnDialDone is called after the dial attempt completes.
	TracePgconnDialDone(ctx context.Context, data TraceConnectDialDoneData)

	// TracePgconnTLS is called before TLS negotiation begins. It is not called if TLS is not configured.
	TracePgconnTLS(ctx context.Context, data TraceConnectTLSData) context.Context

	// TracePgconnTLSDone is called after TLS negotiation completes.
	TracePgconnTLSDone(ctx context.Context, data TraceConnectTLSDoneData)

	// TracePgconnAuth is called before the authentication exchange with the server.
	TracePgconnAuth(ctx context.Context, data TraceConnectAuthData) context.Context

	// TracePgconnAuthDone is called after the authentication exchange completes.
	TracePgconnAuthDone(ctx context.Context, data TraceConnectAuthDoneData)
}

type TraceConnectResolveData struct {
	Host string
}

type TraceConnectResolveDoneData struct {
	Host  string
	Addrs []string
	Err   error
}

type TraceConnectDialData struct {
	Network string
	Address string
	Host    string // original hostname before resolution
}

type TraceConnectDialDoneData struct {
	Network string
	Address string
	Host    string
	Err     error
}

type TraceConnectTLSData struct {
	Host string // original hostname
}

type TraceConnectTLSDoneData struct {
	Host string
	Err  error
}

type TraceConnectAuthData struct {
	Host string // original hostname
}

type TraceConnectAuthDoneData struct {
	Host       string
	AuthMethod string // "ok", "cleartext", "md5", "scram-sha-256", "gss", or empty on error before auth method is known
	Err        error
}
