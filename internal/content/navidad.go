// Package content holds the Spanish copy for the Navidad journey page.
// Strings are copied byte-for-byte from PLAN §5 (via the T0.1 kickoff).
// Do not edit wording, accents, or punctuation without the copy gate.
package content

// Hero is the opening block of the page.
type Hero struct {
	Kicker    string
	Title     string
	TitleGold string
	Subtitle  string
	Cue       string
}

// Chunk is one reading unit. Source keeps <hl> tags for the highlight markup (T1).
type Chunk struct {
	ID       string
	Source   string
	Citation string
}

// Reveal is the closing scripture reveal.
type Reveal struct {
	Source   string
	Citation string
}

// CTA is the call to action block.
type CTA struct {
	Heading       string
	Body          string
	MapsLabel     string
	FacebookLabel string
	Closing       string
	Signoff       string
	Signature     string
}

// Church holds the church details. All values are placeholders until the copy gate clears them.
type Church struct {
	Name        string
	Address     string
	Times       string
	MapsURL     string
	FacebookURL string
}

// Page is the full content for /celebraciones/navidad.
type Page struct {
	Hero   Hero
	Chunks []Chunk
	Reveal Reveal
	CTA    CTA
	Church Church
}

// Navidad is the content for the page.
var Navidad = Page{
	Hero: Hero{
		Kicker:    "Presenta:",
		Title:     "MÁS ALLÁ DE LAS",
		TitleGold: "LUCES",
		Subtitle:  "Una historia sobre la esperanza que Dios hizo resplandecer en medio de las tinieblas.",
		Cue:       "Desliza para descubrir",
	},
	Chunks: []Chunk{
		{
			ID:       "C1",
			Source:   "El pueblo que <hl>andaba en</hl> tinieblas vio gran luz; <hl>los que</hl> moraban en tierra de sombra de muerte, luz resplandeció sobre ellos.",
			Citation: "Isaías 9:2",
		},
		{
			ID:     "C2",
			Source: "Cada Navidad nuestra ciudad se llena de luces. Las encontramos en las calles, las casas, los árboles y los regalos. Son parte de una temporada que nos invita a celebrar.",
		},
		{
			ID:     "C3",
			Source: "Pero existe una luz mucho más grande que todas ellas.",
		},
		{
			ID:     "C4",
			Source: "Quizá esta Navidad no sea como esperabas. Tal vez estés atravesando momentos de soledad, dificultades económicas, una relación desgastada, enfermedad o tristeza. Circunstancias que pueden hacer que estos días se sientan más oscuros.",
		},
		{
			ID:     "C5",
			Source: "Sin embargo, en medio de las tinieblas, Dios no dejó al ser humano sin esperanza: cumplió su promesa enviando a su Hijo.",
		},
		{
			ID:     "C6",
			Source: "Jesucristo, la Luz que vino al mundo, vivió en perfecta obediencia, murió en la cruz por nuestros pecados y resucitó para darnos vida.",
		},
		{
			ID:     "C7",
			Source: "En Él encontramos la respuesta de Dios a nuestra mayor necesidad: ser reconciliados con nuestro Creador.",
		},
		{
			ID:     "C8",
			Source: "La verdadera esperanza de la Navidad no está en nuestras circunstancias, los regalos o las tradiciones. Está en Cristo.",
		},
		{
			ID:     "C9",
			Source: "Él es la verdadera Luz, y quienes ponen su confianza en Él reciben perdón, reconciliación con Dios y la esperanza de la vida eterna.",
		},
	},
	Reveal: Reveal{
		Source:   "Otra vez Jesús les habló, diciendo: Yo soy la luz del mundo; el que me sigue, no andará en tinieblas, sino que tendrá la luz de la vida.",
		Citation: "Juan 8:12",
	},
	CTA: CTA{
		Heading:       "NO CAMINES SOLO",
		Body:          "Conocer a Cristo también nos invita a caminar junto a otros. Te invitamos a un lugar donde puedes escuchar la Palabra de Dios, crecer en la fe y compartir la vida con otros.",
		MapsLabel:     "Cómo llegar",
		FacebookLabel: "Facebook",
		Closing:       "Que en estas fechas puedan recordar con alegría el regalo más grande que hemos recibido: Jesucristo, nuestro Salvador. Que su luz llene sus corazones de esperanza y que la gracia de Dios acompañe sus vidas hoy y siempre.",
		Signoff:       "Feliz Navidad",
		Signature:     "Luis y Anahí",
	},
	Church: Church{
		Name:        "INP Emanuel Dios Con Nosotros",
		Address:     "Av Insurgentes 450, San Jerónimo, 64630 Monterrey, N.L.",
		Times:       "Domingo, 11:30 a. m. – 1:00 p. m.",
		MapsURL:     "https://maps.app.goo.gl/mueVegHfptY63vpL7",
		FacebookURL: "https://www.facebook.com/inpemanuelmty",
	},
}
