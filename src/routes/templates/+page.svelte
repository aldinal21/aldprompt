<script lang="ts">
	import type { PageData } from './$types';
	import { goto } from '$app/navigation';
	import { addToast } from '$lib/toastStore';

	let { data }: { data: PageData } = $props();

	let searchQuery = $state(data.search);
	let selectedCategory = $state<string | null>(data.selectedCategory);
	let confirmDeleteId = $state<string | null>(null);

	async function updateFilters() {
		const url = new URL(window.location.href);
		if (searchQuery) {
			url.searchParams.set('q', searchQuery);
		} else {
			url.searchParams.delete('q');
		}

		if (selectedCategory) {
			url.searchParams.set('category', selectedCategory);
		} else {
			url.searchParams.delete('category');
		}

		await goto(url.toString(), { replaceState: true, keepFocus: true });
	}

	async function handleSearch(e: Event) {
		const target = e.target as HTMLInputElement;
		searchQuery = target.value;
		await updateFilters();
	}

	async function handleCategoryChange(e: Event) {
		const target = e.target as HTMLSelectElement;
		selectedCategory = target.value || null;
		await updateFilters();
	}

	async function deletePrompt(id: string) {
		const formData = new FormData();
		formData.append('id', id);

		const response = await fetch('?/deletePrompt', {
			method: 'POST',
			body: formData
		});

		if (response.ok) {
			addToast('Template deleted successfully', 'success');
			confirmDeleteId = null;
			const url = new URL(window.location.href);
			await goto(url.toString(), { invalidateAll: true });
		} else {
			addToast('Failed to delete template', 'error');
		}
	}
</script>

<div class="space-y-8">
	<!-- Header -->
	<div class="flex justify-between items-center">
		<div>
			<h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">Template Directory</h1>
			<p class="text-slate-500 dark:text-slate-400 mt-1">Full management: search, filter, preview, edit, and delete templates.</p>
		</div>
		<a
			href="/templates/new"
			class="inline-flex items-center justify-center px-4 py-2 bg-indigo-600 hover:bg-indigo-700 dark:bg-primary-dark dark:hover:bg-primary-darkest text-white text-sm font-medium rounded-lg shadow-sm transition-colors"
		>
			Create Template
		</a>
	</div>

	<!-- Filter Controls -->
	<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-col md:flex-row gap-4 items-center justify-between transition-colors">
		<!-- Search -->
		<div class="relative w-full md:max-w-md">
			<div class="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none text-slate-400 dark:text-slate-500">
				<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
				</svg>
			</div>
			<input
				type="text"
				value={searchQuery}
				oninput={handleSearch}
				placeholder="Search templates by title or description..."
				class="block w-full pl-10 pr-3 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm"
			/>
		</div>

		<!-- Category Filter -->
		<div class="w-full md:w-64">
			<select
				value={selectedCategory || ''}
				onchange={handleCategoryChange}
				class="block w-full px-3 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium text-sm bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100"
			>
				<option value="">All Categories</option>
				{#each data.categories as cat (cat.id)}
					<option value={cat.id}>{cat.icon} {cat.name}</option>
				{/each}
			</select>
		</div>
	</div>

	<!-- Directory Grid/List -->
	<div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden transition-colors">
		{#if data.prompts.length === 0}
			<div class="p-12 text-center">
				<p class="text-slate-400 dark:text-slate-500 text-sm">No templates found matching your criteria.</p>
			</div>
		{:else}
			<div class="divide-y divide-slate-100 dark:divide-slate-800">
				{#each data.prompts as prompt (prompt.id)}
					<div class="p-6 flex flex-col md:flex-row md:items-center justify-between gap-4 hover:bg-slate-50/50 dark:hover:bg-slate-950/30 transition-colors">
						<a href="/templates/{prompt.id}" class="space-y-1 flex-1 min-w-0 block hover:opacity-85">
							<div class="flex items-center gap-2.5 flex-wrap">
								<h3 class="font-semibold text-slate-900 dark:text-slate-100 truncate text-base">{prompt.title}</h3>
								{#if prompt.category}
									<span
										class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold border"
										style="background-color: {prompt.category.color}15; border-color: {prompt.category.color}40; color: {prompt.category.color}"
									>
										<span>{prompt.category.icon}</span>
										<span>{prompt.category.name}</span>
									</span>
								{/if}
							</div>
							{#if prompt.description}
								<p class="text-sm text-slate-500 dark:text-slate-400 max-w-3xl leading-relaxed">
									{prompt.description}
								</p>
							{/if}
						</a>

						<div class="flex items-center gap-2 shrink-0 self-end md:self-center">
							<a
								href="/templates/{prompt.id}/use"
								class="inline-flex items-center justify-center gap-1 px-3 py-1.5 bg-primary-lightest/40 dark:bg-primary-dark/20 hover:bg-primary-lightest/80 dark:hover:bg-primary-dark/40 text-primary-darkest dark:text-primary-light text-xs font-semibold rounded-lg transition-colors border border-primary-light/30"
							>
								<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
									<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
								</svg>
								<span>Use</span>
							</a>
							<a
								href="/templates/{prompt.id}/edit"
								class="inline-flex items-center justify-center p-2 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors border border-slate-200 dark:border-slate-800"
								title="Edit"
							>
								<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
									<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
								</svg>
							</a>

							{#if confirmDeleteId === prompt.id}
								<div class="flex items-center gap-1 bg-rose-50 dark:bg-rose-950/20 border border-rose-200 dark:border-rose-900/50 rounded-lg p-1">
									<button
										onclick={() => deletePrompt(prompt.id)}
										class="px-2.5 py-1 bg-rose-600 hover:bg-rose-700 text-white text-xs font-semibold rounded"
									>
										Confirm
									</button>
									<button
										onclick={() => confirmDeleteId = null}
										class="px-2.5 py-1 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-medium rounded"
									>
										Cancel
									</button>
								</div>
							{:else}
								<button
									onclick={() => confirmDeleteId = prompt.id}
									class="inline-flex items-center justify-center p-2 text-rose-600 dark:text-rose-400 hover:bg-rose-50 dark:hover:bg-rose-950/30 rounded-lg transition-colors border border-rose-200 dark:border-rose-900/40"
									title="Delete"
								>
									<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
										<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
									</svg>
								</button>
							{/if}
						</div>
					</div>
				{/each}
			</div>
		{/if}
	</div>
</div>
