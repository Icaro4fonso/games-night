// What the server sends for a Multiverso Clash match (api/games/multiverso/view.go).
export interface CardInfo {
	id: string;
	name: string;
	collection: string;
	kind: 'creature' | 'action' | 'reaction';
	cost: number;
	atk: number;
	hp: number;
	keywords: string[];
	text: string;
	flavor?: string;
	cant_attack?: boolean;
	legendary?: boolean;
	/** "any" or "small" when the action is aimed at an enemy creature. */
	aim?: string;
	/** "any" when the action is aimed at one of your own creatures. */
	aim_own?: string;
	copies: number;
	trigger?: string;
	/** The place of the card in its collection, like 3 of 18. */
	number: number;
	total: number;
}

export interface CreatureView {
	uid: number;
	card: string;
	atk: number;
	hp: number;
	sick: boolean;
	attacked: boolean;
	can_attack: boolean;
	held?: boolean;
	hidden?: boolean;
	wanted?: boolean;
	ability?: boolean;
	off?: boolean;
}

export interface PlayerView {
	index: number;
	id: string;
	collection: string;
	hp: number;
	energy: number;
	max_energy: number;
	hand: number;
	deck: number;
	discard: number;
	alive: boolean;
	crown: boolean;
	field: CreatureView[];
	traps: number;
	bet_used: boolean;
	graveyard: string[];
	plays: number;
	picks: number;
	drafting?: boolean;
	mat: string;
	team: number;
}

export interface GameEvent {
	seq: number;
	uid?: number;
	uid2?: number;
	card?: string;
	kind: 'roll' | 'damage' | 'heal' | 'draw' | 'play' | 'attack' | 'trap' | 'die' | 'crown' | 'out' | 'text' | 'special';
	player: number;
	value?: number;
	text: string;
}

export interface Collection {
	id: string;
	name: string;
	about: string;
	preset?: string[];
}

export interface MatchView {
	phase: 'pick' | 'play' | 'over';
	turn: number;
	round: number;
	me: number;
	arena: boolean;
	slots: number;
	support: number;
	start_hp: number;
	remaining_ms: number;
	players: PlayerView[];
	hand: string[];
	my_traps: string[];
	cards: Record<string, CardInfo>;
	events: GameEvent[];
	winner?: string;
	winners?: string[];
	teams?: boolean;
	quick?: boolean;
	turn_seconds: number;
	offer?: string[];
	picked?: string[];
	draft_picks?: number;
	mats?: { id: string; name: string }[];
	collections?: Collection[];
}

export const keywordNames: Record<string, string> = {
	protetor: 'Escudo',
	agil: 'Rápido',
	sorteio: 'Sorteio',
	impacto: 'Impacto'
};

export const keywordHelp: Record<string, string> = {
	protetor: 'Os inimigos precisam atacar esta criatura antes de qualquer outra coisa.',
	agil: 'Pode atacar no turno em que entra em campo.',
	sorteio: 'Rola 1D6 e o resultado decide o efeito.',
	impacto: 'Se destruir uma criatura, o dano que sobra vai para o dono dela.'
};

/** The colors of each collection, for its cards. */
export const palette: Record<string, { c1: string; c2: string; glow: string; sky1: string; sky2: string }> = {
	gatos: { c1: '#3fe6ff', c2: '#7a3cff', glow: '#3fe6ff88', sky1: '#140a2e', sky2: '#4a1f9a' },
	caes: { c1: '#ffa94d', c2: '#8a4a1e', glow: '#ffa94d88', sky1: '#2a1408', sky2: '#8a4a1e' }
};
