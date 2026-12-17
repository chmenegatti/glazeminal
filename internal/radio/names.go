package radio

import "strings"

// genres liga o gênero em português (busca e exibição) à tag do Radio
// Browser, que é em inglês.
var genres = [][2]string{
	{"notícias", "news"}, {"clássica", "classical"}, {"eletrônica", "electronic"},
	{"esportes", "sports"}, {"falada", "talk"}, {"religiosa", "religious"},
	{"infantil", "kids"}, {"sertanejo", "sertanejo"}, {"gospel", "gospel"},
	{"rock", "rock"}, {"jazz", "jazz"}, {"pop", "pop"}, {"samba", "samba"},
	{"mpb", "mpb"}, {"forró", "forro"}, {"pagode", "pagode"}, {"funk", "funk"},
	{"reggae", "reggae"}, {"blues", "blues"}, {"country", "country"},
	{"lofi", "lofi"}, {"ambiente", "ambient"}, {"anos 80", "80s"},
	{"anos 90", "90s"}, {"dance", "dance"}, {"hip hop", "hip hop"},
	{"metal", "metal"}, {"latina", "latin"}, {"instrumental", "instrumental"},
	{"educativa", "educational"},
}

// tagEN devolve a tag em inglês de um gênero em português ("" se não é um
// gênero conhecido).
func tagEN(pt string) string {
	pt = strings.ToLower(strings.TrimSpace(pt))
	for _, g := range genres {
		if g[0] == pt {
			return g[1]
		}
	}
	return ""
}

// TagsPT traduz as tags conhecidas, com o original entre parênteses quando
// difere ("news" → "notícias (news)"); as outras ficam como vieram.
func TagsPT(tags []string) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
	find:
		for _, g := range genres {
			if strings.EqualFold(g[1], t) {
				if g[0] != strings.ToLower(t) {
					t = g[0] + " (" + t + ")"
				}
				break find
			}
		}
		out = append(out, t)
	}
	return out
}

// CountryName é o nome em português do país pelo código ISO 3166-1 alfa-2;
// código desconhecido volta como veio (em maiúsculas).
func CountryName(code string) string {
	code = strings.ToUpper(code)
	if n, ok := countries[code]; ok {
		return n
	}
	return code
}

var countries = map[string]string{
	"AD": "Andorra", "AE": "Emirados Árabes Unidos", "AF": "Afeganistão", "AG": "Antígua e Barbuda",
	"AI": "Anguila", "AL": "Albânia", "AM": "Armênia", "AO": "Angola", "AQ": "Antártida",
	"AR": "Argentina", "AS": "Samoa Americana", "AT": "Áustria", "AU": "Austrália", "AW": "Aruba",
	"AX": "Ilhas Åland", "AZ": "Azerbaijão", "BA": "Bósnia e Herzegovina", "BB": "Barbados",
	"BD": "Bangladesh", "BE": "Bélgica", "BF": "Burkina Faso", "BG": "Bulgária", "BH": "Bahrein",
	"BI": "Burundi", "BJ": "Benin", "BL": "São Bartolomeu", "BM": "Bermudas", "BN": "Brunei",
	"BO": "Bolívia", "BQ": "Caribe Neerlandês", "BR": "Brasil", "BS": "Bahamas", "BT": "Butão",
	"BV": "Ilha Bouvet", "BW": "Botsuana", "BY": "Belarus", "BZ": "Belize", "CA": "Canadá",
	"CC": "Ilhas Cocos", "CD": "Congo (RDC)", "CF": "República Centro-Africana", "CG": "Congo",
	"CH": "Suíça", "CI": "Costa do Marfim", "CK": "Ilhas Cook", "CL": "Chile", "CM": "Camarões",
	"CN": "China", "CO": "Colômbia", "CR": "Costa Rica", "CU": "Cuba", "CV": "Cabo Verde",
	"CW": "Curaçao", "CX": "Ilha Christmas", "CY": "Chipre", "CZ": "Tchéquia", "DE": "Alemanha",
	"DJ": "Djibuti", "DK": "Dinamarca", "DM": "Dominica", "DO": "República Dominicana",
	"DZ": "Argélia", "EC": "Equador", "EE": "Estônia", "EG": "Egito", "EH": "Saara Ocidental",
	"ER": "Eritreia", "ES": "Espanha", "ET": "Etiópia", "FI": "Finlândia", "FJ": "Fiji",
	"FK": "Ilhas Malvinas", "FM": "Micronésia", "FO": "Ilhas Faroé", "FR": "França", "GA": "Gabão",
	"GB": "Reino Unido", "GD": "Granada", "GE": "Geórgia", "GF": "Guiana Francesa", "GG": "Guernsey",
	"GH": "Gana", "GI": "Gibraltar", "GL": "Groenlândia", "GM": "Gâmbia", "GN": "Guiné",
	"GP": "Guadalupe", "GQ": "Guiné Equatorial", "GR": "Grécia", "GS": "Ilhas Geórgia do Sul e Sandwich do Sul",
	"GT": "Guatemala", "GU": "Guam", "GW": "Guiné-Bissau", "GY": "Guiana", "HK": "Hong Kong",
	"HM": "Ilhas Heard e McDonald", "HN": "Honduras", "HR": "Croácia", "HT": "Haiti", "HU": "Hungria",
	"ID": "Indonésia", "IE": "Irlanda", "IL": "Israel", "IM": "Ilha de Man", "IN": "Índia",
	"IO": "Território Britânico do Oceano Índico", "IQ": "Iraque", "IR": "Irã", "IS": "Islândia",
	"IT": "Itália", "JE": "Jersey", "JM": "Jamaica", "JO": "Jordânia", "JP": "Japão", "KE": "Quênia",
	"KG": "Quirguistão", "KH": "Camboja", "KI": "Quiribati", "KM": "Comores", "KN": "São Cristóvão e Névis",
	"KP": "Coreia do Norte", "KR": "Coreia do Sul", "KW": "Kuwait", "KY": "Ilhas Cayman",
	"KZ": "Cazaquistão", "LA": "Laos", "LB": "Líbano", "LC": "Santa Lúcia", "LI": "Liechtenstein",
	"LK": "Sri Lanka", "LR": "Libéria", "LS": "Lesoto", "LT": "Lituânia", "LU": "Luxemburgo",
	"LV": "Letônia", "LY": "Líbia", "MA": "Marrocos", "MC": "Mônaco", "MD": "Moldávia",
	"ME": "Montenegro", "MF": "São Martinho", "MG": "Madagascar", "MH": "Ilhas Marshall",
	"MK": "Macedônia do Norte", "ML": "Mali", "MM": "Mianmar", "MN": "Mongólia", "MO": "Macau",
	"MP": "Ilhas Marianas do Norte", "MQ": "Martinica", "MR": "Mauritânia", "MS": "Montserrat",
	"MT": "Malta", "MU": "Maurício", "MV": "Maldivas", "MW": "Malawi", "MX": "México",
	"MY": "Malásia", "MZ": "Moçambique", "NA": "Namíbia", "NC": "Nova Caledônia", "NE": "Níger",
	"NF": "Ilha Norfolk", "NG": "Nigéria", "NI": "Nicarágua", "NL": "Países Baixos", "NO": "Noruega",
	"NP": "Nepal", "NR": "Nauru", "NU": "Niue", "NZ": "Nova Zelândia", "OM": "Omã", "PA": "Panamá",
	"PE": "Peru", "PF": "Polinésia Francesa", "PG": "Papua-Nova Guiné", "PH": "Filipinas",
	"PK": "Paquistão", "PL": "Polônia", "PM": "Saint-Pierre e Miquelon", "PN": "Ilhas Pitcairn",
	"PR": "Porto Rico", "PS": "Palestina", "PT": "Portugal", "PW": "Palau", "PY": "Paraguai",
	"QA": "Catar", "RE": "Reunião", "RO": "Romênia", "RS": "Sérvia", "RU": "Rússia", "RW": "Ruanda",
	"SA": "Arábia Saudita", "SB": "Ilhas Salomão", "SC": "Seicheles", "SD": "Sudão", "SE": "Suécia",
	"SG": "Singapura", "SH": "Santa Helena", "SI": "Eslovênia", "SJ": "Svalbard e Jan Mayen",
	"SK": "Eslováquia", "SL": "Serra Leoa", "SM": "San Marino", "SN": "Senegal", "SO": "Somália",
	"SR": "Suriname", "SS": "Sudão do Sul", "ST": "São Tomé e Príncipe", "SV": "El Salvador",
	"SX": "Sint Maarten", "SY": "Síria", "SZ": "Essuatíni", "TC": "Ilhas Turks e Caicos",
	"TD": "Chade", "TF": "Terras Austrais Francesas", "TG": "Togo", "TH": "Tailândia",
	"TJ": "Tadjiquistão", "TK": "Tokelau", "TL": "Timor-Leste", "TM": "Turcomenistão",
	"TN": "Tunísia", "TO": "Tonga", "TR": "Turquia", "TT": "Trinidad e Tobago", "TV": "Tuvalu",
	"TW": "Taiwan", "TZ": "Tanzânia", "UA": "Ucrânia", "UG": "Uganda",
	"UM": "Ilhas Menores Distantes dos EUA", "US": "Estados Unidos", "UY": "Uruguai",
	"UZ": "Uzbequistão", "VA": "Vaticano", "VC": "São Vicente e Granadinas", "VE": "Venezuela",
	"VG": "Ilhas Virgens Britânicas", "VI": "Ilhas Virgens Americanas", "VN": "Vietnã",
	"VU": "Vanuatu", "WF": "Wallis e Futuna", "WS": "Samoa", "XK": "Kosovo", "YE": "Iêmen",
	"YT": "Mayotte", "ZA": "África do Sul", "ZM": "Zâmbia", "ZW": "Zimbábue",
}
