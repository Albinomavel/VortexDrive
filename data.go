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
	"🐢 Lentidão": {
		{Options: "Sistema lento ou travando"},
		{Options: "Computador demora pra ligar"},
		{Options: "Computador esquentando ou fazendo muito barulho"},
	},
	"🖨️ Impressora": {
		{Options: "Impressora não imprime"},
		{Options: "Fila travada"},
		{Options: "Impressora não encontrada"},
	},
}
var catalogInstruction = map[string]string{
	"Computador sem internet":  "Verifique se o cabo de rede está bem conectado e se o roteador está com as luzes de forma correta. Deseja continuar?",
	"Internet lenta":           "verifique se o sinal está forte, se possui muitas pessoas utilizando a rede ou se existem downloads em andamento. Deseja continuar?",
	"Conexão caindo toda hora": "Verifique se o cabo está firma e se as luzes do roteador oscilam de forma quando a internet cai. Deseja continuar?",
}

//INTERNET
//{Command: "ip ip -br addr show dev wlp3s0"},

//{Command: "ping -c 4 google.com"},

//{Command: "ip -s lunk"},
