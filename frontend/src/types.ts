export interface ApiResponse {
    allowed: boolean;
    count: number;
    limit: number;
    window: string;
    resetIn: number; // milliseconds
    algo: string
}

export type UserId = string;

export interface RequestHistoryEntry {
    id: string; // uuid or timestamp-based id
    user: UserId;
    allowed: boolean;
    count: number;
    at: number
}
