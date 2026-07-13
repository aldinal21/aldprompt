<script lang="ts">
	import type { PageData } from './$types';
	import { parseVariables } from '$lib/utils';
	import { addToast } from '$lib/toastStore';
	import { onMount } from 'svelte';

	let { data }: { data: PageData } = $props();

	const variables = parseVariables(data.prompt.content);
	let values = $state<Record<string, string>>({});

	onMount(() => {
		const initial: Record<string, string> = {};
		variables.forEach(v => {
			initial[v.name] = '';
		});
		values = initial;
	});

	let compiledPreview = $derived.by(() => {
		let output = data.prompt.content;
		variables.forEach(v => {
			const val = values[v.name];
			if (val) {
				const migrated = v.raw.replace(/[-\/\\^$*+?.()|[\]{}]/g, '\\$&');
				const regex = new RegExp(migrated, 'g');
				output = output.replace(regex, `<span class="bg-indigo-100 dark:bg-indigo-950/70 text-indigo-800 dark:text-indigo-300 font-semibold px-1 rounded border border-indigo-200/50 dark:border-indigo-800">${val}</span>`);
			} else {
				const migrated = v.raw.replace(/[-\/\\^$*+?.()|[\]{}]/g, '\\$&');
				const regex = new RegExp(migrated, 'g');
				output = output.replace(regex, `<span class="bg-slate-100 dark:bg-slate-800 text-slate-400 dark:text-slate-500 font-semibold px-1 rounded border border-dashed border-slate-300 dark:border-slate-700">${v.name}</span>`);
			}
		});
		return output;
	});

	let compiledText = $derived.by(() => {
		let output = data.prompt.content;
		variables.forEach(v => {
			const val = values[v.name] || '';
			const migrated = v.raw.replace(/[-\/\\^$*+?.()|[\]{}]/g, '\\$&');
			const regex = new RegExp(migrated, 'g');
			output = output.replace(regex, val);
		});
		return output;
	});

	async function copyToClipboard() {
		const text = compiledText;
		if (navigator.clipboard && window.isSecureContext) {
			try {
				await navigator.clipboard.writeText(text);
				addToast('Copied to clipboard!', 'success');
				return;
			} catch (err) {
				// fallback
			}
		}

		const textarea = document.createElement('textarea');
		textarea.value = text;
		textarea.style.position = 'fixed';
		textarea.style.opacity = '0';
		document.body.appendChild(textarea);
		textarea.focus();
		textarea.select();
		
		try {
			const successful = document.execCommand('copy');
			if (successful) {
				addToast('Copied to clipboard!', 'success');
			} else {
				addToast('Failed to copy text', 'error');
			}
		} catch (err) {
			addToast('Copy failed', 'error');
		} finally {
			document.body.removeChild(textarea);
		}
	}
</script>

<div class="space-y-6">
	<!-- Breadcrumbs & Back -->
	<div class="flex items-center gap-4">
		<a
			href="/templates/{data.prompt.id}"
			class="inline-flex items-center justify-center p-2 text-slate-500 dark:text-slate-400 hover:text-slate-800 dark:hover:text-slate-100 hover:bg-slate-100 dark:hover:bg-slate-800 rounded-lg transition-colors border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900"
			title="Back to Detail"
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
						<a href="/templates/{data.prompt.id}" class="ml-1 hover:text-slate-700 dark:hover:text-slate-200 md:ml-2">Detail</a>
					</div>
				</li>
				<li>
					<div class="flex items-center">
						<svg class="w-6 h-6 text-slate-400 dark:text-slate-500" fill="currentColor" viewBox="0 0 20 20">
							<path fill-rule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clip-rule="evenodd" />
						</svg>
						<span class="ml-1 text-slate-700 dark:text-slate-200 md:ml-2">Use Template</span>
					</div>
				</li>
			</ol>
		</nav>
	</div>

	<!-- Playground Header -->
	<div>
		<div class="flex items-center gap-2">
			<h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">Run / Use Template</h1>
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
		<p class="text-slate-500 dark:text-slate-400 mt-1 font-medium">Active: <span class="text-slate-800 dark:text-slate-200">{data.prompt.title}</span></p>
	</div>

	<div class="grid grid-cols-1 lg:grid-cols-2 gap-8 items-start">
		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm space-y-6 transition-colors">
			<h2 class="text-lg font-bold text-slate-950 dark:text-slate-50 flex items-center gap-2">
				<span>📝</span>
				<span>Template Variables</span>
			</h2>

			{#if variables.length === 0}
				<div class="p-6 text-center bg-slate-50 dark:bg-slate-950 border border-dashed border-slate-200 dark:border-slate-800 rounded-lg">
					<p class="text-slate-400 dark:text-slate-500 text-sm">No variables detected in this prompt template.</p>
				</div>
			{:else}
				<div class="space-y-4">
					{#each variables as variable (variable.name)}
						<div>
							<label for="var-{variable.name}" class="block text-sm font-semibold text-slate-700 dark:text-slate-300 capitalize">
								{variable.name}
							</label>
							{#if variable.type === 'text'}
								<textarea
									id="var-{variable.name}"
									bind:value={values[variable.name]}
									placeholder="Enter {variable.name} text..."
									rows="4"
									class="mt-1 block w-full px-3 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm font-sans"
								></textarea>
							{:else}
								<input
									type="text"
									id="var-{variable.name}"
									bind:value={values[variable.name]}
									placeholder="Enter {variable.name}..."
									class="mt-1 block w-full px-3 py-2 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm"
								/>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</div>

		<div class="bg-white dark:bg-slate-900 p-6 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm flex flex-col h-full space-y-4 transition-colors">
			<div class="flex items-center justify-between">
				<h2 class="text-lg font-bold text-slate-950 dark:text-slate-50 flex items-center gap-2">
					<span>👁️</span>
					<span>Live Preview</span>
				</h2>
				<button
					onclick={copyToClipboard}
					class="inline-flex items-center gap-2 px-3 py-1.5 bg-slate-900 dark:bg-primary-dark hover:bg-slate-800 dark:hover:bg-primary-darkest text-white text-xs font-semibold rounded-lg shadow-sm transition-colors cursor-pointer"
				>
					<svg class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
						<path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 5H6a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2v-1M8 5a2 2 0 002 2h2a2 2 0 002-2M8 5a2 2 0 012-2h2a2 2 0 012 2m0 0h2a2 2 0 012 2v3m2 4H10m0 0l3-3m-3 3l3 3" />
					</svg>
					<span>Copy compiled text</span>
				</button>
			</div>

			<div class="flex-1 bg-slate-950 text-slate-100 p-6 rounded-lg font-mono text-sm leading-relaxed whitespace-pre-wrap break-words border border-slate-800 dark:border-slate-900 min-h-64">
				{@html compiledPreview}
			</div>
		</div>
	</div>
</div>
