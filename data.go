package main

type Problem struct {
	Options     string
	Instruction string
	Command     string
}

var catalogProblem = map[string][]Problem{
	"🌐 Internet": {
		{Options: "Computador sem internet"},
		{Options: "Internet lenta"},
		{Options: "Conexão caindo toda hora"},
	},
	"🖨️ Impressora": {
		{Options: "Impressora não imprime"},
		{Options: "Fila travada"},
		{Options: "Impressora não encontrada"},
	},
}
var catalogInstruction = map[string]string{
	"Computador sem internet":   "Garanta que o cabo de rede está bem conectado e o roteador com as luzes de forma correta. Deseja continuar?",
	"Internet lenta":            "Garanta que o sinal está forte, se possui muitas pessoas utilizando a rede ou se existem downloads em andamento. Deseja continuar?",
	"Conexão caindo toda hora":  "Garanta que o cabo está firme e se as luzes do roteador oscilam quando a internet cai. Deseja continuar?",
	"Impressora não imprime":    "Garanta que o cabo de energia está devidamente conectado e se nenhuma luz pisca intermitentemente. Deseja continuar?",
	"Fila travada":              "Garanta que a impressora está com as luzes de tinta apagadas ou acesas de forma constante. Deseja continuar?",
	"Impressora não encontrada": "Se for conexão por cabo, garanta que está firme. Caso não, garanta que a impressora está ligada e as luzes de energia estão ligadas. Deseja continuar?",
}

//INTERNET
//{Command: "ip ip -br addr show dev wlp3s0"},

//{Command: "ping -c 4 google.com"},

//{Command: "ip -s lunk"},
