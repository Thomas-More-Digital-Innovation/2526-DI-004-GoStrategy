import type { GameHistoryResponse, GameInfo, User, UserStats } from '#lib/types/game.js';
import type { BoardSetup, ExportedBoardSetup } from '#lib/types/board-setup.js';
import type {
	AddFriendRequest,
	ChangePasswordRequest,
	CreateBoardSetupRequest,
	CreateUserRequest,
	FriendCodeResponse,
	FriendListResponse,
	FriendPreviewResponse,
	Friendship,
	GameListResponse,
	LoginRequest,
	ReconnectableGameResponse,
	UpdateBoardSetupRequest
} from '#lib/types/generated/models.js';
import { parseApiMessage } from '#lib/utils/api.js';

export interface ApiError extends Error {
	type?: string;
	status?: number;
}

const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080';

function getCookie(name: string): string {
	if (typeof document === 'undefined') return '';
	const value = `; ${document.cookie}`;
	const parts = value.split(`; ${name}=`);
	if (parts.length === 2) return parts.pop()?.split(';').shift() || '';
	return '';
}

async function request<T>(path: string, options?: RequestInit): Promise<T> {
	const response = await fetch(`${API_BASE}${path}`, {
		credentials: 'include',
		...options,
		headers: {
			'Content-Type': 'application/json',
			'X-XSRF-TOKEN': getCookie('XSRF-TOKEN'),
			...options?.headers
		}
	});

	if (
		response.status === 401 &&
		!path.includes('/refresh') &&
		!path.includes('/login') &&
		!path.includes('/password')
	) {
		try {
			await auth.refresh();
			return request<T>(path, options);
		} catch (err) {
			throw new Error('Session expired', { cause: err });
		}
	}

	if (!response.ok) {
		const text = await response.text();
		const { message, type } = parseApiMessage(text);
		const error = new Error(message) as ApiError;
		error.type = type;
		error.status = response.status;
		throw error;
	}

	return response.json();
}

async function requestVoid(path: string, options?: RequestInit): Promise<void> {
	const response = await fetch(`${API_BASE}${path}`, {
		credentials: 'include',
		...options,
		headers: {
			'Content-Type': 'application/json',
			'X-XSRF-TOKEN': getCookie('XSRF-TOKEN'),
			...options?.headers
		}
	});

	if (
		response.status === 401 &&
		!path.includes('/refresh') &&
		!path.includes('/login') &&
		!path.includes('/password')
	) {
		try {
			await auth.refresh();
			return requestVoid(path, options);
		} catch (err) {
			throw new Error('Session expired', { cause: err });
		}
	}

	if (!response.ok) {
		const text = await response.text();
		const { message, type } = parseApiMessage(text);
		const error = new Error(message) as ApiError;
		error.type = type;
		throw error;
	}
}

// Auth
export const auth = {
	login: (username: string, password: string) =>
		requestVoid('/users/login', {
			method: 'POST',
			body: JSON.stringify({ username, password } satisfies LoginRequest)
		}),

	register: (username: string, password: string) =>
		requestVoid('/users/register', {
			method: 'POST',
			body: JSON.stringify({ username, password } satisfies CreateUserRequest)
		}),

	refresh: () => requestVoid('/users/refresh', { method: 'POST' }),

	logout: () => requestVoid('/users/logout', { method: 'POST' }),

	getMe: () => request<User>('/users/me'),

	changePassword: (oldPassword: string, newPassword: string, confirmPassword: string) =>
		requestVoid('/users/me/password', {
			method: 'POST',
			body: JSON.stringify({
				old_password: oldPassword,
				new_password: newPassword,
				confirm_password: confirmPassword
			} satisfies ChangePasswordRequest)
		})
};

// Games
export const games = {
	create: (gameType: string, ai1: string, ai2: string) =>
		request<GameInfo>('/games', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ gameType, ai1, ai2 })
		}),

	list: () => request<GameInfo[]>('/games'),

	getReconnectable: () => request<ReconnectableGameResponse>('/users/me/reconnectable'),

	abandon: (gameId: string) => requestVoid(`/games/${gameId}`, { method: 'DELETE' }),
	getHistory: (gameId: string) => request<GameHistoryResponse>(`/games/${gameId}/history`),
	listForUser: (userId: number, limit: number = 50, offset: number = 0) =>
		request<GameListResponse>(`/users/${userId}/games?limit=${limit}&offset=${offset}`)
};

// Users
export const users = {
	getByName: (username: string) => request<User>(`/users/by-name/${encodeURIComponent(username)}`)
};

// Stats
export const stats = {
	getMine: () => request<UserStats>('/users/me/stats'),
	getForUser: (userId: number) => request<UserStats>(`/users/${userId}/stats`)
};

// Friends
export const friends = {
	list: () => request<FriendListResponse>('/friends'),

	getCode: () => request<FriendCodeResponse>('/users/me/friend-code', { method: 'POST' }),

	regenerateCode: () =>
		request<FriendCodeResponse>('/users/me/friend-code/regenerate', { method: 'POST' }),

	preview: (code: string) =>
		request<FriendPreviewResponse>(`/friends/preview?code=${encodeURIComponent(code)}`),

	sendRequest: (code: string) =>
		request<Friendship>('/friends/requests', {
			method: 'POST',
			body: JSON.stringify({ code } satisfies AddFriendRequest)
		}),

	accept: (id: number) => requestVoid(`/friends/requests/${id}/accept`, { method: 'POST' }),

	remove: (id: number) => requestVoid(`/friends/${id}`, { method: 'DELETE' })
};

// Board Setups
export const boardSetups = {
	list: () => request<BoardSetup[]>('/board-setups'),

	getOne: (id: number) => request<BoardSetup>(`/board-setups/${id}`),

	create: (data: CreateBoardSetupRequest) =>
		requestVoid('/board-setups', {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(data)
		}),

	update: (id: number, data: UpdateBoardSetupRequest) =>
		requestVoid(`/board-setups/${id}`, {
			method: 'PUT',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify(data)
		}),

	delete: (id: number) => requestVoid(`/board-setups/${id}`, { method: 'DELETE' }),

	export: (id: number) => request<ExportedBoardSetup>(`/board-setups/${id}/export`),

	exportAllZip: () => downloadBlob('/board-setups/export', 'board_setups.zip')
};

async function downloadBlob(path: string, filename: string): Promise<void> {
	const response = await fetch(`${API_BASE}${path}`, {
		credentials: 'include',
		headers: {
			'X-XSRF-TOKEN': getCookie('XSRF-TOKEN')
		}
	});
	if (!response.ok) {
		throw new Error('Failed to download file');
	}
	const blob = await response.blob();
	const url = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = url;
	a.download = filename;
	document.body.appendChild(a);
	a.click();
	document.body.removeChild(a);
	URL.revokeObjectURL(url);
}

// Monitoring
export const monitoring = {
	health: () => request<{ status: string }>('/health')
};
