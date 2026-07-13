<script lang="ts">
	import type { PageData } from './$types';
	import { goto } from '$app/navigation';
	import { addToast } from '$lib/toastStore';

	let { data }: { data: PageData } = $props();
	let confirmDelete = $state(false);

	async function deletePrompt() {
		const formData = new FormData();
		formData.append('id', data.prompt.id);

		const response = await fetch('/templates?/deletePrompt', {
			method: 'POST',
			body: formData
		});

		if (response.ok) {
			addToast('Template deleted successfully', 'success');
			await goto('/templates');
		} else {
			addToast('Failed to delete template', 'error');
		}
	}
</script>

<div class="space-y-6">
	<!-- Breadcrumbs & Back -->
	<div class="flex items-center gap-4">
		<a
			href="/templates"
			class="inline-flex items-center justify-center p-2 text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900"
			title="Back to Templates"
		>
			<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
				<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
			</svg>
		</a>
		<nav class="flex text-sm font-medium text-slate-500 dark:text-slate-400" aria-label="Breadcrumb">
			<ol class="inline-flex items-center space-x-1 md:space-x-3">
				<li class="inline-flex items-center">
					<a href="/templates" class="hover:text-slate-700 dark:hover:text-slate-200">Templates</a>
				</li>
				<li>
					<div class="flex items-center">
						<svg class="w-6 h-6 text-slate-400 dark:text-slate-500" fill="currentColor" viewBox="0 0 20 20">
							<path fill-rule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clip-rule="evenodd" />
						</svg>
						<span class="ml-1 text-slate-700 dark:text-slate-200 md:ml-2">Detail</span>
					</div>
				</li>
			</ol>
		</nav>
	</div>

	<!-- Detail View Card -->
	<div class="bg-white dark:bg-slate-900 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm overflow-hidden max-w-4xl transition-colors">
		<div class="p-8 space-y-6">
			<!-- Header Info -->
			<div class="flex justify-between items-start gap-4">
				<div class="space-y-1.5 flex-1 min-w-0">
					<div class="flex items-center gap-2.5 flex-wrap">
						<h1 class="text-2xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">{data.prompt.title}</h1>
						{#if data.prompt.category}
							<span
								class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full text-xs font-semibold border"
								style="background-color: {data.prompt.category.color}15; border-color: {data.prompt.category.color}40; color: {data.prompt.category.color}"
							>
								<span>{data.prompt.category.icon}</span>
								<span>{data.prompt.category.name}</span>
							</span>
						{/if}
					</div>
					{#if data.prompt.description}
						<p class="text-slate-500 dark:text-slate-400 leading-relaxed">{data.prompt.description}</p>
					{/if}
				</div>

				<!-- Actions Header -->
				<div class="flex items-center gap-2 shrink-0">
					<a
						href="/templates/{data.prompt.id}/use"
						class="inline-flex items-center justify-center gap-1.5 px-4 py-2 bg-primary-medium hover:bg-primary-dark text-white text-sm font-semibold rounded-lg shadow-sm transition-colors cursor-pointer"
					>
						<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
						</svg>
						<span>Use Template</span>
					</a>
					<a
						href="/templates/{data.prompt.id}/edit"
						class="inline-flex items-center justify-center p-2 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900"
						title="Edit Template"
					>
						<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
						</svg>
					</a>

					{#if confirmDelete}
						<div class="flex items-center gap-1 bg-rose-50 dark:bg-rose-950/20 border border-rose-200 dark:border-rose-900/50 rounded-lg p-1">
							<button
								onclick={deletePrompt}
								class="px-2.5 py-1 bg-rose-600 hover:bg-rose-700 text-white text-xs font-semibold rounded"
							>
								Confirm
							</button>
							<button
								onclick={() => confirmDelete = false}
								class="px-2.5 py-1 text-slate-600 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-800 text-xs font-medium rounded"
							>
								Cancel
							</button>
						</div>
					{:else}
						<button
							onclick={() => confirmDelete = true}
							class="inline-flex items-center justify-center p-2 text-rose-600 dark:text-rose-450 hover:bg-rose-50 dark:hover:bg-rose-950/30 rounded-lg transition-colors border border-rose-200 dark:border-rose-900/50 bg-white dark:bg-slate-900"
							title="Delete Template"
						>
							<svg class="h-5 w-5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
								<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
							</svg>
						</button>
					{/if}
				</div>
			</div>

			<!-- Template Content Display -->
			<div class="space-y-2 pt-6 border-t border-slate-100 dark:border-slate-850">
				<h3 class="text-sm font-semibold text-slate-750 dark:text-slate-300">Template Raw Content</h3>
				<div class="bg-slate-950 text-slate-100 p-6 rounded-lg font-mono text-sm leading-relaxed whitespace-pre-wrap break-words border border-slate-800 dark:border-slate-900">
					{data.prompt.content}
				</div>
			</div>
		</div>
	</div>
</div>
