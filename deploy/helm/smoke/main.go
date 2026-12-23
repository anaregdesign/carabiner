// Command smoke checks a disposable chart installation over a TLS port-forward.
// Use a fresh ID for each write, then the same ID for reads on other replicas.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"connectrpc.com/connect"
	flashlight "github.com/anaregdesign/flashlight/sdks/go"
	searchlight "github.com/anaregdesign/searchlight/sdks/go"
	whistle "github.com/anaregdesign/whistle/sdks/go"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18443", "host:port of the forwarded HTTPS listener")
	server := flag.String("server", "", "DNS name on the serving certificate")
	dir := flag.String("tls", "", "directory with ca.pem, cert.pem and key.pem")
	ns := flag.String("namespace", "app", "product Namespace")
	id := flag.String("id", "", "unique lowercase alphanumeric run ID")
	mode := flag.String("mode", "read", "write, read or deny (with the Whistle operator identity)")
	hosted := flag.Bool("searchlight", true, "false when the release omits Searchlight and must answer 404")
	flag.Parse()
	if *server == "" || *dir == "" || !regexp.MustCompile(`^[a-z0-9]+$`).MatchString(*id) ||
		(*mode != "read" && *mode != "write" && *mode != "deny") || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	err := run(ctx, "https://"+*addr, *server, *dir, *ns, *id, *mode, *hosted)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("PASS", *mode, *id)
}

func run(ctx context.Context, url, server, dir, ns, id, mode string, hosted bool) error {
	cert, err := tls.LoadX509KeyPair(filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem"))
	if err != nil {
		return err
	}
	pem, err := os.ReadFile(filepath.Join(dir, "ca.pem"))
	if err != nil {
		return err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return errors.New("no trusted CA in ca.pem")
	}
	client := &http.Client{
		Transport: &http.Transport{ForceAttemptHTTP2: true, TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: server, Certificates: []tls.Certificate{cert},
		}},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	defer client.CloseIdleConnections()
	db := flashlight.NewClient(client, url).Namespace(ns)
	key := flashlight.Key{Collection: "tickets", ID: flashlight.ID(id)}
	if mode == "deny" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url+"/readyz", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNotFound {
			return fmt.Errorf("expected 404 for /readyz on the RPC listener, got %s", resp.Status)
		}
		_, err = db.Get(ctx, key)
		if connect.CodeOf(err) != connect.CodePermissionDenied {
			return fmt.Errorf("expected permission_denied for operator Get, got %v", err)
		}
		return nil
	}

	search, err := searchlight.NewClient(client, url)
	if err != nil {
		return err
	}
	queue, err := whistle.NewClient(client, url, ns)
	if err != nil {
		return err
	}
	const index = "articles"
	var meta *searchlight.DescribeIndexResponse
	if hosted {
		meta, err = search.DescribeIndex(ctx, ns, index)
		if err != nil {
			return fmt.Errorf("Searchlight DescribeIndex: %w", err)
		}
	} else if _, err := search.DescribeIndex(ctx, ns, index); connect.CodeOf(err) != connect.CodeUnimplemented {
		// An omitted product has no registered handler, so dispatch returns 404.
		return fmt.Errorf("expected an unregistered Searchlight, got %v", err)
	}
	if mode == "write" {
		if _, err := db.Put(ctx, key, fmt.Sprintf(`{"status":%q}`, id), flashlight.Exists(false)); err != nil {
			return fmt.Errorf("Flashlight Put: %w", err)
		}
		if hosted {
			item := searchlight.Put(id, 1, &searchlight.Field{Name: "body", Text: id})
			_, err := search.Write(ctx, &searchlight.WriteRequest{
				Namespace: ns, Index: index, Epoch: meta.Epoch, Changes: []*searchlight.Change{item},
			})
			if err != nil {
				return fmt.Errorf("Searchlight Write: %w", err)
			}
		}
		if err := deliver(ctx, queue, id); err != nil {
			return err
		}
	}
	doc, err := db.Get(ctx, key)
	if err != nil {
		return fmt.Errorf("Flashlight Get: %w", err)
	}
	if doc.Fields["status"].GetStringValue() != id {
		return errors.New("Flashlight document mismatch")
	}
	if hosted {
		result, err := search.Get(ctx, &searchlight.GetRequest{Namespace: ns, Index: index, Epoch: meta.Epoch, Id: id})
		if err != nil {
			return fmt.Errorf("Searchlight Get: %w", err)
		}
		fields := result.Document.GetPut().GetFields()
		if result.Document.GetId() != id || len(fields) != 1 || fields[0].Name != "body" || fields[0].Text != id {
			return errors.New("Searchlight document mismatch")
		}
	}
	if _, err := queue.LookupPublish(ctx, "jobs", id); err != nil {
		return fmt.Errorf("Whistle LookupPublish: %w", err)
	}
	return nil
}

func deliver(ctx context.Context, queue *whistle.Client, id string) error {
	pub, err := queue.Publish(ctx, &whistle.Message{Topic: "jobs", Id: id, Data: []byte(id)})
	if err != nil {
		return fmt.Errorf("Whistle Publish: %w", err)
	}
	for {
		p, err := queue.Pull(ctx, "pull", whistle.LaneNormal, 0, "smoke")
		if err != nil {
			return fmt.Errorf("Whistle Pull: %w", err)
		}
		if p.Delivery == nil {
			continue
		}
		if p.Delivery.PublicationId != pub.PublicationId || string(p.Delivery.Message.GetData()) != id {
			return errors.New("unexpected Whistle delivery, refusing to acknowledge")
		}
		ack, err := queue.Ack(ctx, p.Receipt)
		if err != nil {
			return fmt.Errorf("Whistle Ack: %w", err)
		}
		if ack.Disposition != whistle.StateAcknowledged {
			return errors.New("Whistle delivery not acknowledged")
		}
		return nil
	}
}
