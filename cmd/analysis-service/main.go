// Command analysis-service e o lado Go do split: recebe os incidentes que o lado
// Java extrai do JFR, persiste, investiga (loop do agente) e despacha o laudo.
package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/MarcosAAlbanoJunior/why-jvm-mcp/internal/api"
	"github.com/MarcosAAlbanoJunior/why-jvm-mcp/internal/config"
	"github.com/MarcosAAlbanoJunior/why-jvm-mcp/internal/llm"
	"github.com/MarcosAAlbanoJunior/why-jvm-mcp/internal/sink"
	"github.com/MarcosAAlbanoJunior/why-jvm-mcp/internal/store"
)

func main() {
	cfg := config.FromEnv()

	st, err := store.NewFileStore(cfg.StoreDir)
	if err != nil {
		log.Fatalf("nao foi possivel abrir o store em %q: %v", cfg.StoreDir, err)
	}
	if cfg.StoreTTL > 0 {
		go runStoreJanitor(st, cfg.StoreTTL)
	}

	if cfg.IngestToken == "" {
		log.Println("AVISO: WHYJVM_INGEST_TOKEN vazio — ingest SEM auth (apenas dev).")
	}

	provider, err := llm.FromEnv()
	if err != nil {
		log.Fatalf("provider LLM: %v", err)
	}

	snk, err := sink.FromEnv()
	if err != nil {
		log.Fatalf("sink: %v", err)
	}

	srv := api.NewServer(st, api.Options{
		Token:           cfg.IngestToken,
		Provider:        provider,
		Sink:            snk,
		AutoInvestigate: cfg.AutoInvestigate,
	})
	storeTTL := "off"
	if cfg.StoreTTL > 0 {
		storeTTL = cfg.StoreTTL.String()
	}
	log.Printf("analysis-service ouvindo em %s (store=%s, store_ttl=%s, provider=%s, sink=%s, auto_investigate=%v)",
		cfg.Addr, cfg.StoreDir, storeTTL, provider.Name(), cmp.Or(os.Getenv("WHYJVM_SINK"), "log"), cfg.AutoInvestigate)
	if err := http.ListenAndServe(cfg.Addr, srv); err != nil {
		log.Fatalf("servidor encerrou: %v", err)
	}
}

// runStoreJanitor apaga periodicamente os incidentes em disco mais velhos que o
// TTL, mantendo o store enxuto sem banco. Cadencia derivada do TTL (1min a 1h).
func runStoreJanitor(st *store.FileStore, ttl time.Duration) {
	interval := ttl / 4
	if interval < time.Minute {
		interval = time.Minute
	}
	if interval > time.Hour {
		interval = time.Hour
	}
	for range time.Tick(interval) {
		if n, err := st.DeleteOlderThan(ttl); err != nil {
			log.Printf("janitor do store falhou: %v", err)
		} else if n > 0 {
			log.Printf("janitor: %d incidente(s) acima do TTL (%s) removido(s)", n, ttl)
		}
	}
}
