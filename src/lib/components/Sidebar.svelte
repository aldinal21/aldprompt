<script lang="ts">
	import { page } from '$app/stores';
	import { themeStore, setTheme } from '$lib/themeStore';
</script>

<aside class="w-64 bg-primary-darkest dark:bg-slate-900 text-slate-100 flex flex-col h-screen border-r border-primary-dark dark:border-slate-800 transition-colors">
	<div class="h-16 flex items-center px-6 border-b border-primary-dark dark:border-slate-800">
		<a href="/" class="flex items-center gap-2 font-bold text-lg text-primary-lightest">
			<span>⚙️</span>
			<span>aldprompt</span>
		</a>
	</div>

	<nav class="flex-1 px-4 py-6 space-y-1.5 overflow-y-auto">
		<a
			href="/"
			class="flex items-center gap-3 px-4 py-2.5 rounded-lg text-sm font-medium transition-all {$page.url.pathname === '/' ? 'bg-primary-medium text-white shadow-sm' : 'text-primary-lightest/80 hover:text-white hover:bg-primary-dark/50 dark:hover:bg-slate-800'}"
		>
			<span>📊</span>
			<span>Dashboard</span>
		</a>
		<a
			href="/templates"
			class="flex items-center gap-3 px-4 py-2.5 rounded-lg text-sm font-medium transition-all {$page.url.pathname.startsWith('/templates') ? 'bg-primary-medium text-white shadow-sm' : 'text-primary-lightest/80 hover:text-white hover:bg-primary-dark/50 dark:hover:bg-slate-800'}"
		>
			<span>🗂️</span>
			<span>Templates</span>
		</a>
		<a
			href="/categories"
			class="flex items-center gap-3 px-4 py-2.5 rounded-lg text-sm font-medium transition-all {$page.url.pathname.startsWith('/categories') ? 'bg-primary-medium text-white shadow-sm' : 'text-primary-lightest/80 hover:text-white hover:bg-primary-dark/50 dark:hover:bg-slate-800'}"
		>
			<span>🏷️</span>
			<span>Categories</span>
		</a>
	</nav>

	<!-- Sidebar Footer & Theme Toggle -->
	<div class="p-4 border-t border-primary-dark dark:border-slate-800 bg-primary-darkest/40 dark:bg-slate-900/40">
		<div class="flex flex-col gap-2.5">
			<div class="flex items-center justify-between text-xs text-primary-lightest/60">
				<span>Theme Selector</span>
			</div>
			<div class="grid grid-cols-3 gap-1 bg-primary-dark/40 dark:bg-slate-950 p-1 rounded-lg border border-primary-dark/60 dark:border-slate-800 text-xs">
				<button
					onclick={() => setTheme('light')}
					title="Light Mode"
					class="py-1 px-1 rounded text-center transition-all cursor-pointer flex items-center justify-center gap-1 {$themeStore === 'light' ? 'bg-primary-medium text-white font-medium shadow-sm' : 'text-primary-lightest/70 hover:text-white'}"
				>
					<span>☀️</span>
				</button>
				<button
					onclick={() => setTheme('dark')}
					title="Dark Mode"
					class="py-1 px-1 rounded text-center transition-all cursor-pointer flex items-center justify-center gap-1 {$themeStore === 'dark' ? 'bg-primary-medium text-white font-medium shadow-sm' : 'text-primary-lightest/70 hover:text-white'}"
				>
					<span>🌙</span>
				</button>
				<button
					onclick={() => setTheme('system')}
					title="System Settings"
					class="py-1 px-1 rounded text-center transition-all cursor-pointer flex items-center justify-center gap-1 {$themeStore === 'system' ? 'bg-primary-medium text-white font-medium shadow-sm' : 'text-primary-lightest/70 hover:text-white'}"
				>
					<span>💻</span>
				</button>
			</div>
			<div class="flex items-center justify-between text-xs text-primary-lightest/40 pt-1">
				<span>v0.1.0</span>
				<span>SQLite DB</span>
			</div>
		</div>
	</div>
</aside>
