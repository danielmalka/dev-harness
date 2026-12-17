package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/danielmalka/dev-harness/internal/decidir"
)

// servirDecidir serves the form on a free loopback port and waits for the owner: the validated answers go to stdout once and
// the exit is 0; Cancelar, a closed tab or ctx done is 2; `espera` (0 = no limit) running out is 3 (PRD-038 R16 to R20, R35).
func servirDecidir(ctx context.Context, p decidir.Perguntas, espera time.Duration, gravar func([]byte) error, semNavegador bool, stdout, stderr io.Writer) int {
	srv := decidir.NovoServidor(p, time.Now)
	return servirComServidor(ctx, srv, espera, gravar, semNavegador, stdout, stderr)
}

func servirComServidor(ctx context.Context, srv *decidir.Servidor, espera time.Duration, gravar func([]byte) error, semNavegador bool, stdout, stderr io.Writer) int {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		printError(stderr, err.Error())
		return decidirErro
	}
	if err := srv.DefinirEndereco(ln.Addr().String()); err != nil {
		ln.Close()
		printError(stderr, err.Error())
		return decidirErro
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	served := make(chan error, 1)
	go func() { served <- hs.Serve(ln) }()

	url := "http://" + ln.Addr().String() + "/"
	fmt.Fprintln(stderr, "dh decidir: formulário em "+url)
	// With --sem-navegador the URL above is all the owner gets: for a tunnel (ssh -L) or to open by hand (PRD-038 R27).
	if !semNavegador {
		if err := abrirURL(url); err != nil {
			fmt.Fprintln(stderr, "dh decidir: não consegui abrir o navegador ("+err.Error()+"); abra a URL acima")
		}
	}

	var expira <-chan time.Time
	if espera > 0 {
		t := time.NewTimer(espera)
		defer t.Stop()
		expira = t.C
	}
	code := decidirEnviou
	var saida []byte
	var r decidir.Resposta
	select {
	case r = <-srv.Resultado():
	case <-ctx.Done():
		code = decidirCancelou
	case <-expira:
		code = decidirEsgotou
	case err := <-served:
		printError(stderr, err.Error())
		return decidirErro
	}
	// Close the session under the send's lock: a send accepted before it wins over an interrupt or a timeout that fired at the
	// same moment (the browser already got its 200); one that arrives after gets 409.
	if late, ok := srv.Encerrar(); ok && !late.Cancelada {
		r, code = late, decidirEnviou
	}
	if code == decidirEnviou {
		if r.Cancelada {
			code = decidirCancelou
		} else {
			saida = r.JSON
		}
	}
	sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := hs.Shutdown(sctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		hs.Close()
	}
	if saida != nil {
		if _, err := fmt.Fprintf(stdout, "%s\n", saida); err != nil {
			printError(stderr, "não consegui escrever as respostas: "+err.Error())
			return decidirErro
		}
		if gravar != nil {
			if err := gravar(append(saida, '\n')); err != nil {
				printError(stderr, "não consegui gravar a cópia: "+err.Error())
				return decidirErro
			}
		}
	}
	return code
}
