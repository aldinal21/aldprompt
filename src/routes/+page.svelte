<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();
</script>

<div class="space-y-8">
	<!-- Header -->
	<div>
		<h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">Workspace Dashboard</h1>
		<p class="text-slate-500 dark:text-slate-400 mt-1">Overview of your prompt templates and structure metrics.</p>
	</div>

	<!-- Stats Grid -->
	<div class="grid grid-cols-1 md:grid-cols-3 gap-6">
		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4 transition-colors">
			<div class="p-3 bg-indigo-50 dark:bg-indigo-950/50 rounded-lg text-indigo-600 dark:text-indigo-400">
				<svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
				</svg>
			</div>
			<div>
				<p class="text-sm font-semibold text-slate-500 dark:text-slate-400">Total Templates</p>
				<h3 class="text-2xl font-bold text-slate-950 dark:text-slate-50">{data.stats.totalTemplates}</h3>
			</div>
		</div>

		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4 transition-colors">
			<div class="p-3 bg-teal-50 dark:bg-teal-950/50 rounded-lg text-teal-600 dark:text-teal-400">
				<svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 7h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
				</svg>
			</div>
			<div>
				<p class="text-sm font-semibold text-slate-500 dark:text-slate-400">Active Categories</p>
				<h3 class="text-2xl font-bold text-slate-950 dark:text-slate-50">{data.stats.activeCategories}</h3>
			</div>
		</div>

		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex items-center gap-4 transition-colors">
			<div class="p-3 bg-amber-50 dark:bg-amber-950/50 rounded-lg text-amber-600 dark:text-amber-400">
				<svg class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 9l3 3-3 3m5 0h3M5 20h14a2 2 0 002-2V6a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
				</svg>
			</div>
			<div>
				<p class="text-sm font-semibold text-slate-500 dark:text-slate-400">Total Variables</p>
				<h3 class="text-2xl font-bold text-slate-950 dark:text-slate-50">{data.stats.totalVariables}</h3>
			</div>
		</div>
	</div>

	<!-- Navigation Cards -->
	<div class="grid grid-cols-1 md:grid-cols-2 gap-6 pt-4">
		<a
			href="/templates"
			class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm hover:border-primary-light dark:hover:border-primary-medium hover:shadow-md transition-all group"
		>
			<h3 class="font-bold text-lg text-slate-900 dark:text-slate-50 group-hover:text-primary-medium dark:group-hover:text-primary-light transition-colors flex items-center gap-2">
				<span>🗂️</span>
				<span>Go to Templates</span>
			</h3>
			<p class="text-slate-500 dark:text-slate-400 text-sm mt-2">Manage and list all your templates, perform search, use templates, and deletions.</p>
		</a>

		<a
			href="/categories"
			class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm hover:border-primary-light dark:hover:border-primary-medium hover:shadow-md transition-all group"
		>
			<h3 class="font-bold text-lg text-slate-900 dark:text-slate-50 group-hover:text-primary-medium dark:group-hover:text-primary-light transition-colors flex items-center gap-2">
				<span>🏷️</span>
				<span>Go to Categories</span>
			</h3>
			<p class="text-slate-500 dark:text-slate-400 text-sm mt-2">Manage categories, icons, and color highlights for prompt classification.</p>
		</a>
	</div>
</div>
