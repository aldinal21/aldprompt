import { writable } from 'svelte/store';
import type { ToastMessage, ToastType } from '$lib/utils';

export const toasts = writable<ToastMessage[]>([]);

export function addToast(message: string, type: ToastType = 'success', duration = 3000) {
	const id = Math.random().toString(36).substring(2, 9);
	toasts.update((all) => [...all, { id, message, type }]);

	setTimeout(() => {
		removeToast(id);
	}, duration);
}

export function removeToast(id: string) {
	toasts.update((all) => all.filter((t) => t.id !== id));
}
