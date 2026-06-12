// MatchStory types — mirrors internal/model/types.go exactly

export interface MatchStory {
  matchId: number;
  competition: string;
  stage: string;
  date: string;
  home: TeamInfo;
  away: TeamInfo;
  intro: Intro[];
  scenes: Scene[];
  players: Player[];
  attribution: string;
}

export interface TeamInfo {
  name: string;
  code: string;
  color: string;
  score: number;
}

export interface Intro {
  kind: "context" | "formation" | "keymen";
  title?: string;
  body?: string;
  home?: FormationInfo;
  away?: FormationInfo;
  homePlan?: string;
  awayPlan?: string;
  playerIds?: number[];
}

export interface FormationInfo {
  formation: string;
  players: FormationSlot[];
}

export interface FormationSlot {
  name: string;
  pos: string;
  number: number;
  x: number;
  y: number;
}

export interface Scene {
  minute: number;
  type: "goal" | "red" | "yellow" | "penalty" | "bigchance" | "save";
  team: "home" | "away";
  title: string;
  narration: string;
  playerIds: number[];
  viz?: SceneViz;
}

export interface SceneViz {
  type: string;
  location?: number[];
  assistLocation?: number[];
}

export interface Player {
  id: number;
  name: string;
  pos: string;
  team: "home" | "away";
  number: number;
  matchStats: MatchStats;
  facts: Fact[];
  spotlight: Spotlight[];
}

export interface MatchStats {
  goals: number;
  assists: number;
  shots: number;
  xg: number;
}

export interface Fact {
  text: string;
  source: string;
}

export interface Spotlight {
  title: string;
  narration: string;
}

export interface MatchSummary {
  matchId: number;
  competition: string;
  stage: string;
  date: string;
  home: { name: string; code: string; score: number };
  away: { name: string; code: string; score: number };
}
