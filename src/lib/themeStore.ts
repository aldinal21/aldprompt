import { writable } from 'svelte/store';

export type Theme = 'light' | 'dark' | 'system';

export const themeStore = writable<Theme>('system');

export function initTheme() {
	if (typeof window === 'undefined') return;
	const savedTheme = localStorage.getItem('theme') as Theme | null;
	const theme = savedTheme || 'system';
	themeStore.set(theme);
	applyTheme(theme);

	// Listen to system changes
	const mediaQuery = window.matchMedia('(prefers-color-scheme: dark)');
	mediaQuery.addEventListener('change', () => {
		themeStore.subscribe(current => {
			if (current === 'system') {
				applyTheme('system');
			}
		})();
	});
}

export function setTheme(theme: Theme) {
	if (typeof window === 'undefined') return;
	localStorage.setItem('theme', theme);
	themeStore.set(theme);
	applyTheme(theme);
}

function applyTheme(theme: Theme) {
	if (typeof window === 'undefined') return;
	const isDark = theme === 'dark' || (theme === 'system' && window.matchMedia('(prefers-color-scheme: dark)').matches);
	if (isDark) {
		document.documentElement.classList.add('dark');
	} else {
		document.documentElement.classList.remove('dark');
	}
}
