// Multiverso Clash, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Multiverso.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import type { Room } from '$lib/api';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import Criatura from './art/Criatura.svelte';
import Acao from './art/Acao.svelte';
import Reacao from './art/Reacao.svelte';

export const info: GameInfo = {
	id: 'multiverso',
	name: 'Multiverso Clash',
	creators: ['EmmusSouza'],
	tagline: 'Cartas de universos diferentes, um dado e partidas rápidas',
	tags: 'Cartas · Duelo · Dados',
	players: '2–4 jogadores',
	minutes: '~5 min',
	synopsis:
		'Um jogo de cartas rápido, para jogar no celular. Cada coleção é um universo (gatos no espaço, por exemplo), mas todas seguem as mesmas regras, então qualquer deck enfrenta qualquer outro. Baixe criaturas, use ações e vire reações, e deixe o dado decidir os momentos de risco.',
	howTo: [
		'Cada pessoa tem 20 de vida e quem chegar a zero perde. Em cada turno você compra 1 carta e joga até 2.',
		'Criaturas (até 3 na mesa) atacam no mesmo turno em que entram: uma criatura do adversário ou direto ele. Ações funcionam na hora. A reação fica virada para baixo e dispara sozinha quando a condição acontece.',
		'O deck tem 15 cartas: pronto, ou por draft (8 vezes você escolhe 1 de 3 cartas). Cartas com um dado rolam 1D6 e o resultado decide o efeito, e um 6 de cartas especiais tem animação própria.',
		'O host pode trocar para o modo completo (energia que cresce, Escudo, aposta no dado, deck de 30 cartas montado por você, arena com coroa e 2 contra 2).'
	],
	roles: [
		{ name: 'Criaturas', team: 'O seu deck', tone: 'good', art: Criatura, text: 'Ficam no campo, atacam e protegem você. Têm custo, ataque (ATQ) e vida (PV).' },
		{ name: 'Ações', team: 'O seu deck', tone: 'good', art: Acao, text: 'Efeito imediato: dano, cura, cartas, e depois vão para o descarte.' },
		{ name: 'Reações', team: 'O seu deck', tone: 'good', art: Reacao, text: 'Viradas para baixo, disparam sozinhas quando alguém ataca ou uma criatura sua cai.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/multiverso/screens/escolha.webp', caption: 'Duas coleções, deck pronto ou draft, e o tapete da sua mesa' },
		{ src: '/games/multiverso/screens/draft.webp', caption: 'No draft você escolhe 1 de 3 cartas, 8 vezes' },
		{ src: '/games/multiverso/screens/tutorial.webp', caption: 'Um tutorial de 3 passos na primeira partida' },
		{ src: '/games/multiverso/screens/mesa.webp', caption: 'A mesa: criaturas, reação virada, cemitério e o que cada carta fez' },
		{ src: '/games/multiverso/screens/cemiterio.webp', caption: 'O cemitério de cada jogador é público e dá para ler cada carta' }
	],
	whyNotStart(room: Room) {
		const teams = !!((room.options ?? {}) as { teams?: boolean }).teams;
		if (teams && room.players.length !== 4) return '2 contra 2 precisa de exatamente 4 pessoas.';
		return null;
	}
};

export default game;
