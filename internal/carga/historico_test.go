package carga

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPercentil(t *testing.T) {
	var cem []time.Duration
	for i := range 100 {
		cem = append(cem, time.Duration(i+1))
	}
	for p, quer := range map[int]time.Duration{50: 50, 95: 95, 99: 99} {
		if v := percentil(cem, p); v != quer {
			t.Errorf("p%d de 1 a 100 = %d", p, v)
		}
	}
	if percentil(nil, 95) != 0 || percentil(cem[:1], 99) != 1 {
		t.Error("nenhum ou um só tempo")
	}
}

func salvarCSV(t *testing.T, linhas ...string) string {
	t.Helper()
	arquivo := filepath.Join(t.TempDir(), "a.csv")
	if err := os.WriteFile(arquivo, []byte(strings.Join(linhas, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return arquivo
}

func TestLerTeste(t *testing.T) {
	const titulos = "numero;inicio;metodo;url;tempo_ms;codigo;resultado" // como os mais antigos
	a, err := LerTeste(salvarCSV(t, titulos,
		"2;2026-01-01 23:59:59.999;GET;u;300,000;500;Internal Server Error", // já é da segunda rodada
		"1;2026-01-01 23:59:59.000;GET;u;100,500;200;OK",
		"3;2026-01-01 23:59:59.500;GET;u;1500,000;;tempo esgotado",
		"4;2026-01-01 23:59:59.500;GET;u;9000,000;;interrompida"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Concluidas != 3 || a.Erros != 2 || a.PorCodigo[0] != 1 || a.Media != 200250*time.Microsecond || a.Maxima != 300*time.Millisecond || a.Duracao != 3*time.Second {
		t.Errorf("análise = %+v", a)
	}
	if s := a.Segundos; len(s) != 3 || s[0].P95 != 100500*time.Microsecond || s[1].P95 != 300*time.Millisecond || s[2].Falhas != 1 || s[2].Respostas != 0 {
		t.Errorf("segundos = %+v", a.Segundos)
	}

	for nome, linhas := range map[string][]string{
		"vazio":       {""},
		"outro CSV":   {"email;nome", "a;b"},
		"sem linhas":  {titulos},
		"tempo ruim":  {titulos, "1;2026-01-01 10:00:00.000;GET;u;NaN;200;OK"},
		"datas ruins": {titulos, "1;2026-01-01 10:00:00.000;GET;u;1;200;OK", "2;1026-01-01 10:00:00.000;GET;u;1;200;OK"},
	} {
		if _, err := LerTeste(salvarCSV(t, linhas...)); err == nil {
			t.Errorf("%s: deveria dar erro", nome)
		}
	}
	if a, err := LerTeste(salvarCSV(t, titulos, "1;2026-01-01 10:00:00.000;GET;u;1,000;200;OK", "2;2026-01")); err != nil || a.Concluidas != 1 {
		t.Errorf("linha pela metade: %+v, %v", a, err)
	}
}

func TestListarTestes(t *testing.T) {
	pasta := t.TempDir()
	for _, nome := range []string{"2026-01-01_10-00-00.000_a.csv", "2026-01-02_10-00-00.000_b\x1b[2J.csv", "notas.csv", ".gitkeep"} {
		if err := os.WriteFile(filepath.Join(pasta, nome), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lista, err := ListarTestes(pasta)
	if err != nil || len(lista) != 2 || lista[0].Nome != "b[2J" || lista[1].Nome != "a" {
		t.Errorf("lista = %+v, erro %v", lista, err)
	}
	if lista, err := ListarTestes(filepath.Join(pasta, "nada")); err != nil || lista != nil {
		t.Errorf("sem a pasta: %v, %v", lista, err)
	}
}
