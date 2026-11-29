package multiverso

import "slices"

// The two old collections, Reino de Ferro and Máfia Felina, are not part of the game any
// more. Their cards stay here as fixtures for the engine tests, which need creatures with
// plain numbers and the common keywords, and are never offered to people.

// allPlayersDraw lets everybody still playing draw n cards.
func (g *game) allDraw(n int) {
	for i, p := range g.s.Players {
		if p.Alive {
			g.draw(i, n)
		}
	}
}

func init() {
	Collections = append(Collections,
		Collection{ID: "reino", Name: "Reino de Ferro"},
		Collection{ID: "mafia", Name: "Máfia Felina"},
	)
	// ---- Reino de Ferro ----
	add(&CardDef{ID: "escudeiro", Flavor: "O escudo é grande. O dono, nem tanto.", Name: "Tobias, Sob Todos os Escudos", Collection: "reino", Kind: KindCreature, Cost: 1, Atk: 1, Hp: 2,
		Text: "Sem habilidade especial."})
	add(&CardDef{ID: "soldado", Flavor: "Vigiou a noite toda. Pelo menos metade dela.", Name: "Sentinela Sonolenta", Collection: "reino", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 2,
		Text: "Sem habilidade especial."})
	add(&CardDef{ID: "arqueiro", Flavor: "O corvo avisa, a flecha conclui.", Name: "Elara Olho-de-Corvo", Collection: "reino", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 1,
		Text:   "Ao entrar em campo, causa 1 de dano a uma criatura inimiga aleatória.",
		OnPlay: func(g *game, p int, c *Creature) { g.strike(p, 1, true) }})
	add(&CardDef{ID: "ferreiro", Flavor: "Toda espada dele nasce estrela. Algumas viram cometa.", Name: "Mestre Brasão, o Forjador", Collection: "reino", Kind: KindCreature, Cost: 2, Atk: 1, Hp: 3,
		Text: "Ao entrar em campo, outra criatura sua aleatória ganha +1 ATQ para sempre.",
		OnPlay: func(g *game, p int, c *Creature) {
			if a := g.randomAlly(p, c); a != nil {
				a.Atk++
				g.log("text", p, 0, Cards[a.Card].Name+" ganhou +1 ATQ.")
			}
		}})
	add(&CardDef{ID: "arauto", Flavor: "Anunciou a guerra com tanto entusiasmo que ninguém quis cancelar.", Name: "Arauto Pavão", Collection: "reino", Kind: KindCreature, Cost: 2, Atk: 1, Hp: 3, Keywords: []string{KwDraw},
		Text:   "Sorteio: role 1D6. Todos os jogadores compram metade do resultado em cartas (arredondado para baixo).",
		OnPlay: func(g *game, p int, c *Creature) { g.allDraw(g.roll(p) / 2) }})
	add(&CardDef{ID: "paladino", Flavor: "Reza antes de bater e pede perdão depois. Nessa ordem.", Name: "Ser Aurelião, Luz da Vila", Collection: "reino", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 4, Keywords: []string{KwProtector, KwDraw},
		Text: "Protetor. Sorteio: role 1D6. Se tirar 5 ou 6, ganha +2 PV.",
		OnPlay: func(g *game, p int, c *Creature) {
			if g.roll(p) >= 5 {
				c.Hp += 2
				g.log("text", p, 0, "O Paladino da Guarda ganhou +2 PV.")
			}
		}})
	add(&CardDef{ID: "cavaleiro_errante", Flavor: "Está sempre indo para algum lugar. Raramente o certo.", Name: "O Cavaleiro Sem Mapa", Collection: "reino", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 2, Keywords: []string{KwAgile},
		Text: "Ágil. Pode atacar no turno em que entra."})
	add(&CardDef{ID: "lanceiro", Flavor: "Resolve os problemas por cima dos outros.", Name: "Lanceiro Trovão", Collection: "reino", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 3, Keywords: []string{KwImpact},
		Text: "Impacto. O dano que sobra de uma criatura destruída vai para o dono dela."})
	add(&CardDef{ID: "mago_corte", Flavor: "Jura que o dado não faz parte do feitiço.", Name: "Arquimago Pergaminho", Collection: "reino", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 2, Keywords: []string{KwDraw},
		Text: "Sorteio: role 1D6. Se tirar 4 ou mais, compre 1 carta.",
		OnPlay: func(g *game, p int, c *Creature) {
			if g.roll(p) >= 4 {
				g.draw(p, 1)
			}
		}})
	add(&CardDef{ID: "catapulta", Flavor: "Pontaria é só uma sugestão. A torta vai.", Name: "Dona Mirta, a Catapulta", Collection: "reino", Kind: KindCreature, Cost: 4, Atk: 0, Hp: 3, CantAttack: true,
		Text:  "Não pode atacar. No fim do seu turno, role 1D6 e cause esse valor em dano a um inimigo aleatório.",
		OnEnd: func(g *game, p int, c *Creature) { g.strike(p, g.roll(p), false) }})
	add(&CardDef{ID: "capitao", Flavor: "A muralha só cai depois dele.", Name: "Capitão Baluarte", Collection: "reino", Kind: KindCreature, Cost: 4, Atk: 3, Hp: 5, Keywords: []string{KwProtector},
		Text: "Protetor: os inimigos precisam atacar esta criatura antes de qualquer outra coisa."})
	add(&CardDef{ID: "rei_sabio", Flavor: "Sábio o bastante para delegar. Rei o bastante para reclamar.", Name: "O Rei que Dorme Lendo", Collection: "reino", Kind: KindCreature, Cost: 5, Atk: 3, Hp: 5,
		Text:   "Ao entrar em campo, você recupera 4 PV.",
		OnPlay: func(g *game, p int, c *Creature) { g.heal(p, 4) }})
	add(&CardDef{ID: "dragao_brasa", Flavor: "Imposto não pago vira churrasco.", Name: "Ignis, o Cobrador", Collection: "reino", Kind: KindCreature, Cost: 7, Atk: 6, Hp: 6, Keywords: []string{KwImpact},
		Text: "Impacto: se destruir uma criatura, o dano que sobra vai para o dono dela."})
	add(&CardDef{ID: "chuva", Flavor: "O céu também sabe ser uma péssima ideia.", Name: "Tempestade de Aço", Collection: "reino", Kind: KindAction, Cost: 4,
		Text: "Causa 2 de dano a todas as criaturas inimigas. Role 1D6: se tirar 6, causa 3.",
		OnPlay: func(g *game, p int, c *Creature) {
			dmg := 2
			if g.roll(p) == 6 {
				dmg = 3
			}
			for _, e := range g.enemies(p) {
				for _, t := range slices.Clone(g.s.Players[e].Field) {
					g.hit(e, t, dmg)
				}
			}
		}})
	add(&CardDef{ID: "bencao", Flavor: "A Coroa paga. Quase sempre.", Name: "Luz do Trono", Collection: "reino", Kind: KindAction, Cost: 2,
		Text: "Você recupera 4 PV.", OnPlay: func(g *game, p int, c *Creature) { g.heal(p, 4) }})
	add(&CardDef{ID: "reforcos", Flavor: "Chegaram atrasados, mas trouxeram o almoço.", Name: "Toque de Corneta", Collection: "reino", Kind: KindAction, Cost: 3,
		Text: "Compre 2 cartas.", OnPlay: func(g *game, p int, c *Creature) { g.draw(p, 2) }})
	add(&CardDef{ID: "muralhas", Flavor: "Mais uma camada de pedra e menos uma de preocupação.", Name: "Pedra sobre Pedra", Collection: "reino", Kind: KindAction, Cost: 3,
		Text: "Todas as suas criaturas ganham +2 PV.",
		OnPlay: func(g *game, p int, c *Creature) {
			for _, t := range g.s.Players[p].Field {
				t.Hp += 2
			}
		}})
	add(&CardDef{ID: "emboscada", Flavor: "Ninguém atravessa a mata sem pagar pedágio.", Name: "Mata Fechada", Collection: "reino", Kind: KindReaction, Cost: 2, Trigger: "attack",
		Text: "Quando uma criatura atacar você ou as suas criaturas, ela sofre 3 de dano.",
		OnAttacked: func(g *game, owner int, attacker *Creature, ap int) bool {
			g.hit(ap, attacker, 3)
			return false
		}})

	// ---- Máfia Felina ----
	add(&CardDef{ID: "gatinho", Flavor: "Mia como se devesse dinheiro a alguém.", Name: "Garoto de Recados", Collection: "mafia", Kind: KindCreature, Cost: 1, Atk: 1, Hp: 2,
		Text: "Sem habilidade especial."})
	add(&CardDef{ID: "siames", Flavor: "Não fala muito. Observa tudo e derruba o resto da mesa.", Name: "Madame Siamesa", Collection: "mafia", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 2, Keywords: []string{KwDraw},
		Text: "Sorteio: role 1D6. Se tirar 5 ou 6, ganha +1 ATQ para sempre.",
		OnPlay: func(g *game, p int, c *Creature) {
			if g.roll(p) >= 5 {
				c.Atk++
				g.log("text", p, 0, "O Siamês Silencioso ganhou +1 ATQ.")
			}
		}})
	add(&CardDef{ID: "beco", Flavor: "Se a coisa apertar, some. E leva o peixe.", Name: "Sombra do Beco", Collection: "mafia", Kind: KindCreature, Cost: 2, Atk: 3, Hp: 1, Keywords: []string{KwAgile},
		Text: "Ágil. Se você tiver rolado um 6 neste turno, volta para a sua mão no fim do turno.",
		OnEnd: func(g *game, p int, c *Creature) {
			pl := &g.s.Players[p]
			if !pl.SixThisTurn || len(pl.Hand) >= HandMax {
				return
			}
			if i := slices.Index(pl.Field, c); i >= 0 {
				pl.Field = slices.Delete(pl.Field, i, i+1)
				pl.Hand = append(pl.Hand, c.Card)
				g.log("text", p, 0, "O Gato de Beco Furtivo escapou de volta para a mão.")
			}
		}})
	add(&CardDef{ID: "pulador", Flavor: "Pula primeiro, pergunta depois. Ou nunca.", Name: "Acrobata dos Neons", Collection: "mafia", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 2, Keywords: []string{KwAgile},
		Text: "Ágil: pode atacar no turno em que entra em campo."})
	add(&CardDef{ID: "ladrao", Flavor: "Roubou a carteira. Deixou o cartão de visitas.", Name: "Pata-Leve", Collection: "mafia", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 2,
		Text: "Ao entrar em campo, compre 1 carta.", OnPlay: func(g *game, p int, c *Creature) { g.draw(p, 1) }})
	add(&CardDef{ID: "vira_lata", Flavor: "O azar dos outros é o café da manhã dele.", Name: "Seu Zé, Mãos de Sorte", Collection: "mafia", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 2,
		Text: "Sempre que qualquer jogador rolar um 1 no dado, ganha +2/+2 para sempre.",
		OnAnyRoll: func(g *game, owner int, c *Creature, roller, v int) {
			if v == 1 {
				c.Atk += 2
				c.Hp += 2
				g.log("text", owner, 0, "O Vira-Lata Oportunista ganhou +2/+2.")
			}
		}})
	add(&CardDef{ID: "preto", Flavor: "Não é azar. É estilo.", Name: "Sete Vidas, Sete Azares", Collection: "mafia", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 3, Keywords: []string{KwDraw},
		Text: "Sorteio: role 1D6. Se tirar 6, compre 1 carta. Se tirar 1, ele sofre 1 de dano.",
		OnPlay: func(g *game, p int, c *Creature) {
			switch g.roll(p) {
			case 6:
				g.draw(p, 1)
			case 1:
				g.hit(p, c, 1)
			}
		}})
	add(&CardDef{ID: "biscoitos", Flavor: "Faz o acordo mais doce da cidade, e o mais caro.", Name: "O Padeiro da Família", Collection: "mafia", Kind: KindCreature, Cost: 4, Atk: 3, Hp: 3, Keywords: []string{KwImpact},
		Text: "Impacto: se destruir uma criatura, o dano que sobra vai para o dono dela."})
	add(&CardDef{ID: "persa", Flavor: "Ninguém chega ao Chefão sem passar pelo almofadão.", Name: "Don Bigodes, o Persa", Collection: "mafia", Kind: KindCreature, Cost: 5, Atk: 4, Hp: 5, Keywords: []string{KwProtector},
		Text: "Protetor: os inimigos precisam atacar esta criatura antes de qualquer outra coisa."})
	add(&CardDef{ID: "maine_coon", Flavor: "Dormiu em cima do plano. O plano agradece.", Name: "O Gigante da Rua Sete", Collection: "mafia", Kind: KindCreature, Cost: 6, Atk: 5, Hp: 6,
		Text: "Sem habilidade especial."})
	add(&CardDef{ID: "novelo", Flavor: "Ninguém sabe de quem é o fio. Todo mundo é culpado.", Name: "Novelo da Discórdia", Collection: "mafia", Kind: KindAction, Cost: 2,
		Text: "Escolha uma criatura aleatória em campo. Role 1D6 para definir o novo controlador (1-2: esquerda; 3-4: em frente; 5-6: direita).",
		OnPlay: func(g *game, p int, c *Creature) {
			type spot struct {
				owner int
				c     *Creature
			}
			var all []spot
			for o, pl := range g.s.Players {
				for _, t := range pl.Field {
					all = append(all, spot{o, t})
				}
			}
			if len(all) == 0 {
				return
			}
			pick := all[g.env.Rng.IntN(len(all))]
			var dest int
			switch v := g.roll(p); {
			case v <= 2:
				dest = g.nextAlive(p)
			case v <= 4:
				dest = g.nextAlive(g.nextAlive(p))
				if dest == p {
					dest = g.nextAlive(p)
				}
			default:
				dest = g.prevAlive(p)
			}
			from := &g.s.Players[pick.owner]
			to := &g.s.Players[dest]
			if dest == pick.owner || len(to.Field) >= g.s.Slots {
				g.log("text", p, 0, Cards[pick.c.Card].Name+" ficou onde estava.")
				return
			}
			from.Field = slices.Delete(from.Field, slices.Index(from.Field, pick.c), slices.Index(from.Field, pick.c)+1)
			pick.c.Sick = !slices.Contains(Cards[pick.c.Card].Keywords, KwAgile)
			to.Field = append(to.Field, pick.c)
			g.log("text", p, 0, Cards[pick.c.Card].Name+" agora obedece a "+g.name(dest)+".")
		}})
	add(&CardDef{ID: "ronronar", Flavor: "Cura qualquer coisa, menos o ego do cachorro.", Name: "Ronrom de Cura", Collection: "mafia", Kind: KindAction, Cost: 2,
		Text: "Você recupera 3 PV.", OnPlay: func(g *game, p int, c *Creature) { g.heal(p, 3) }})
	add(&CardDef{ID: "cesta", Flavor: "Dentro da cesta: caos, um novelo e uma pena.", Name: "Cesta Misteriosa", Collection: "mafia", Kind: KindAction, Cost: 3,
		Text: "Role 1D6 e cause esse valor em dano a uma criatura inimiga aleatória. Se tirar 6, compre 1 carta.",
		OnPlay: func(g *game, p int, c *Creature) {
			v := g.roll(p)
			g.strike(p, v, true)
			if v == 6 {
				g.draw(p, 1)
			}
		}})
	add(&CardDef{ID: "miado", Flavor: "Um bom miado vale mais que mil espadas.", Name: "O Grande Miado", Collection: "mafia", Kind: KindAction, Cost: 1,
		Text: "Compre 1 carta. Role 1D6: se tirar 6, compre mais 1.",
		OnPlay: func(g *game, p int, c *Creature) {
			g.draw(p, 1)
			if g.roll(p) == 6 {
				g.draw(p, 1)
			}
		}})
	add(&CardDef{ID: "garras", Flavor: "Sem manicure, sem piedade.", Name: "Navalha Felina", Collection: "mafia", Kind: KindAction, Cost: 2,
		Text: "Uma criatura sua aleatória ganha +2 ATQ neste turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			if a := g.randomAlly(p, nil); a != nil {
				a.Bonus += 2
				g.log("text", p, 0, Cards[a.Card].Name+" ganhou +2 ATQ neste turno.")
			}
		}})
	add(&CardDef{ID: "bola", Flavor: "Fofa por fora. Estratégica por dentro.", Name: "Bola de Pelo Defensiva", Collection: "mafia", Kind: KindReaction, Cost: 1, Trigger: "attack",
		Text: "Quando uma criatura atacar você ou as suas criaturas, role 1D6: se tirar 3 ou mais, o ataque é cancelado.",
		OnAttacked: func(g *game, owner int, attacker *Creature, ap int) bool {
			if g.roll(owner) >= 3 {
				g.log("text", owner, 0, "O ataque foi cancelado.")
				return true
			}
			return false
		}})
	add(&CardDef{ID: "caixa", Flavor: "Se cabe, dorme. Se não cabe, dorme mesmo assim.", Name: "Esconderijo de Papelão", Collection: "mafia", Kind: KindReaction, Cost: 1, Trigger: "destroyed",
		Text: "Quando uma criatura sua for destruída, ela volta para a sua mão."})

	deck := func(collection string, counts map[string]int) {
		var ids []string
		for id := range counts {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		for _, id := range ids {
			for i := 0; i < counts[id]; i++ {
				Decks[collection] = append(Decks[collection], id)
			}
		}
	}
	deck("reino", map[string]int{
		"escudeiro": 2, "soldado": 2, "arqueiro": 2, "ferreiro": 1, "arauto": 1, "paladino": 2, "cavaleiro_errante": 2,
		"lanceiro": 2, "mago_corte": 2, "catapulta": 1, "capitao": 2, "rei_sabio": 1, "dragao_brasa": 1,
		"chuva": 2, "bencao": 2, "reforcos": 2, "muralhas": 1, "emboscada": 2,
	})
	deck("mafia", map[string]int{
		"gatinho": 2, "siames": 2, "beco": 2, "pulador": 2, "ladrao": 2, "vira_lata": 2, "preto": 1, "biscoitos": 2,
		"persa": 2, "maine_coon": 1, "novelo": 2, "ronronar": 1, "cesta": 2, "miado": 2, "garras": 1, "bola": 2, "caixa": 2,
	})
}
