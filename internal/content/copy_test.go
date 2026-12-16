package content

import "testing"

// Literals are copied from the T0.1 kickoff. They must match navidad.go byte-for-byte.
func TestCopyMatchesKickoff(t *testing.T) {
	p := Navidad

	checks := []struct {
		name, got, want string
	}{
		{"hero kicker", p.Hero.Kicker, "Presenta:"},
		{"hero title", p.Hero.Title, "MÁS ALLÁ DE LAS"},
		{"hero title gold", p.Hero.TitleGold, "LUCES"},
		{"hero subtitle", p.Hero.Subtitle, "Una historia sobre la esperanza que Dios hizo resplandecer en medio de las tinieblas."},
		{"hero cue", p.Hero.Cue, "Desliza para descubrir"},

		{"C1", p.Chunks[0].Source, "El pueblo que <hl>andaba en</hl> tinieblas vio gran luz; <hl>los que</hl> moraban en tierra de sombra de muerte, luz resplandeció sobre ellos."},
		{"C1 citation", p.Chunks[0].Citation, "Isaías 9:2"},
		{"C2", p.Chunks[1].Source, "Cada Navidad nuestra ciudad se llena de luces. Las encontramos en las calles, las casas, los árboles y los regalos. Son parte de una temporada que nos invita a celebrar."},
		{"C3", p.Chunks[2].Source, "Pero existe una luz mucho más grande que todas ellas."},
		{"C4", p.Chunks[3].Source, "Quizá esta Navidad no sea como esperabas. Tal vez estés atravesando momentos de soledad, dificultades económicas, una relación desgastada, enfermedad o tristeza. Circunstancias que pueden hacer que estos días se sientan más oscuros."},
		{"C5", p.Chunks[4].Source, "Sin embargo, en medio de las tinieblas, Dios no dejó al ser humano sin esperanza: cumplió su promesa enviando a su Hijo."},
		{"C6", p.Chunks[5].Source, "Jesucristo, la Luz que vino al mundo, vivió en perfecta obediencia, murió en la cruz por nuestros pecados y resucitó para darnos vida."},
		{"C7", p.Chunks[6].Source, "En Él encontramos la respuesta de Dios a nuestra mayor necesidad: ser reconciliados con nuestro Creador."},
		{"C8", p.Chunks[7].Source, "La verdadera esperanza de la Navidad no está en nuestras circunstancias, los regalos o las tradiciones. Está en Cristo."},
		{"C9", p.Chunks[8].Source, "Él es la verdadera Luz, y quienes ponen su confianza en Él reciben perdón, reconciliación con Dios y la esperanza de la vida eterna."},

		{"reveal source", p.Reveal.Source, "Otra vez Jesús les habló, diciendo: Yo soy la luz del mundo; el que me sigue, no andará en tinieblas, sino que tendrá la luz de la vida."},
		{"reveal citation", p.Reveal.Citation, "Juan 8:12"},

		{"cta heading", p.CTA.Heading, "NO CAMINES SOLO"},
		{"cta body", p.CTA.Body, "Conocer a Cristo también nos invita a caminar junto a otros. Te invitamos a un lugar donde puedes escuchar la Palabra de Dios, crecer en la fe y compartir la vida con otros."},
		{"maps label", p.CTA.MapsLabel, "Cómo llegar"},
		{"facebook label", p.CTA.FacebookLabel, "Facebook"},
		{"closing", p.CTA.Closing, "Que en estas fechas puedan recordar con alegría el regalo más grande que hemos recibido: Jesucristo, nuestro Salvador. Que su luz llene sus corazones de esperanza y que la gracia de Dios acompañe sus vidas hoy y siempre."},
		{"signoff", p.CTA.Signoff, "Feliz Navidad"},
		{"signature", p.CTA.Signature, "Luis y Anahí"},

		{"church name", p.Church.Name, "INP Emanuel Dios Con Nosotros"},
		{"church address", p.Church.Address, "Av Insurgentes 450, San Jerónimo, 64630 Monterrey, N.L."},
		{"church times", p.Church.Times, "Domingo, 11:30 a. m. – 1:00 p. m."},
		{"church maps url", p.Church.MapsURL, "https://maps.app.goo.gl/mueVegHfptY63vpL7"},
		{"church facebook url", p.Church.FacebookURL, "https://www.facebook.com/inpemanuelmty"},
	}

	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s:\n got: %q\nwant: %q", c.name, c.got, c.want)
		}
	}

	if len(p.Chunks) != 9 {
		t.Fatalf("chunk count = %d, want 9", len(p.Chunks))
	}
	for i, id := range []string{"C1", "C2", "C3", "C4", "C5", "C6", "C7", "C8", "C9"} {
		if p.Chunks[i].ID != id {
			t.Errorf("chunk %d id = %q, want %q", i, p.Chunks[i].ID, id)
		}
	}
}
