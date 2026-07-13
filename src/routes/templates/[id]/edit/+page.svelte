<script lang="ts">
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let title = $state(data.prompt.title);
	let description = $state(data.prompt.description || '');
	let categoryId = $state<string | null>(data.prompt.categoryId);
	let content = $state(data.prompt.content);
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
						<span class="ml-1 text-slate-700 dark:text-slate-200 md:ml-2">Edit Template</span>
					</div>
				</li>
			</ol>
		</nav>
	</div>

	<!-- Form Header -->
	<div>
		<h1 class="text-3xl font-bold text-slate-900 dark:text-slate-100 tracking-tight">Edit Template</h1>
		<p class="text-slate-500 dark:text-slate-400 mt-1">Modify your prompt template and parameters.</p>
	</div>

	<form method="POST" class="bg-white dark:bg-slate-900 p-8 rounded-xl border border-slate-200 dark:border-slate-800 shadow-sm space-y-6 max-w-4xl transition-colors">
		<div class="grid grid-cols-1 md:grid-cols-2 gap-6">
			<div>
				<label for="title" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Template Title</label>
				<input
					type="text"
					id="title"
					name="title"
					bind:value={title}
					required
					placeholder="e.g. Write Blog Post, Code Refactor"
					class="mt-1.5 block w-full px-3.5 py-2.5 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm"
				/>
			</div>

			<div>
				<label for="category" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Category</label>
				<select
					id="category"
					name="categoryId"
					bind:value={categoryId}
					class="mt-1.5 block w-full px-3.5 py-2.5 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium text-sm bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100"
				>
					<option value="">Uncategorized</option>
					{#each data.categories as cat (cat.id)}
						<option value={cat.id}>{cat.icon} {cat.name}</option>
					{/each}
				</select>
			</div>
		</div>

		<div>
			<label for="description" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Description (Optional)</label>
			<input
				type="text"
				id="description"
				name="description"
				bind:value={description}
				placeholder="Briefly describe what this template is for..."
				class="mt-1.5 block w-full px-3.5 py-2.5 border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-800 dark:text-slate-100 text-sm"
			/>
		</div>

		<div>
			<div class="flex justify-between items-center mb-1.5">
				<label for="prompt-content" class="block text-sm font-semibold text-slate-700 dark:text-slate-300">Content Template</label>
				<span class="text-xs text-slate-400 dark:text-slate-500 font-medium">Use {"{{"}varName{"}}"} or {"{{"}varName:text{"}}"} format</span>
			</div>

			<textarea
				bind:value={content}
				id="prompt-content"
				name="content"
				required
				placeholder="Hello &#123;&#123;name&#125;&#125;, write a story about &#123;&#123;topic:text&#125;&#125;..."
				class="w-full h-80 p-4 font-mono text-sm leading-relaxed border border-slate-200 dark:border-slate-800 rounded-lg focus:outline-none focus:ring-2 focus:ring-primary-light/20 focus:border-primary-medium bg-white dark:bg-slate-950 text-slate-850 dark:text-slate-100 resize-none overflow-auto"
			></textarea>
		</div>

		<div class="flex items-center justify-end gap-3 pt-4 border-t border-slate-100 dark:border-slate-800">
			<a
				href="/templates/{data.prompt.id}"
				class="px-4 py-2 border border-slate-200 dark:border-slate-800 text-slate-700 dark:text-slate-300 text-sm font-medium rounded-lg hover:bg-slate-50 dark:hover:bg-slate-800 transition-colors bg-white dark:bg-slate-900"
			>
				Cancel
			</a>
			<button
				type="submit"
				class="px-5 py-2 bg-primary-medium hover:bg-primary-dark text-white text-sm font-medium rounded-lg shadow-sm transition-colors cursor-pointer"
			>
				Update Template
			</button>
		</div>
	</form>
</div>
