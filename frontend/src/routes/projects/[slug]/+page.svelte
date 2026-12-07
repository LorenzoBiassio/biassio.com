<script>
	import { onMount } from 'svelte';

	let { data } = $props();

	let missingCapabilities = $state([]);

	onMount(() => {
		const caps = data.project?.demo?.capabilities ?? [];
		const missing = [];
		if (caps.includes('webgpu') && !('gpu' in navigator)) {
			missing.push('WebGPU (navigator.gpu is unavailable in this browser)');
		}
		if (caps.includes('wasm') && typeof WebAssembly === 'undefined') {
			missing.push('WebAssembly');
		}
		missingCapabilities = missing;
	});
</script>

<svelte:head>
	<title>{data.project ? `${data.project.title} — ${data.site.name}` : 'Project Not Found'}</title>
</svelte:head>

<section>
	<a href="/projects" class="back-link">&larr; Back to Projects &amp; Demos</a>

	{#if data.error}
		<p class="notice error">{data.error}</p>
	{:else if data.project}
		{@const project = data.project}
		{@const demo = project.demo}

		<div class="title-row">
			<h1>{project.title}</h1>
			<div class="header-actions">
				{#if demo}
					<a href={demo.play_url} target="_blank" rel="noopener noreferrer" class="btn">
						Open Fullscreen &nearr;
					</a>
				{/if}
				{#if project.repo_url}
					<a
						href={project.repo_url}
						target="_blank"
						rel="noopener noreferrer"
						class="btn secondary"
					>
						Source &nearr;
					</a>
				{/if}
			</div>
		</div>

		<p class="description">{project.description}</p>

		<div class="tag-list meta">
			{#each project.tags ?? [] as tag}
				<span class="tag">{tag}</span>
			{/each}
			{#if demo}
				<span class="tag accent">{demo.kind}</span>
				{#each demo.capabilities ?? [] as cap}
					<span class="tag accent">{cap}</span>
				{/each}
				{#if demo.cross_origin_isolated}
					<span class="tag accent">COOP/COEP Isolated</span>
				{/if}
				{#if demo.isolated_db}
					<span class="tag accent">Isolated SQLite DB</span>
				{/if}
			{/if}
		</div>

		{#if missingCapabilities.length > 0}
			<div class="notice warn">
				<strong>Browser compatibility notice:</strong> This demo uses
				{missingCapabilities.join(', ')}. It may not run as expected in your current browser.
			</div>
		{/if}

		{#if demo}
			{#if demo.display === 'embed' && demo.kind !== 'external'}
				<div class="iframe-container">
					<iframe
						src={demo.play_url}
						title={project.title}
						allow="fullscreen; pointer-lock; cross-origin-isolated"
					></iframe>
				</div>
			{:else}
				<div class="launch-card">
					<h2>Standalone Demo</h2>
					<p>
						{#if demo.cross_origin_isolated}
							This demo runs in its own top-level viewport so the server can apply strict
							<code>COOP</code>/<code>COEP</code> isolation headers for threaded WASM / WebGPU.
						{:else}
							This demo is designed to run in a dedicated full-viewport window.
						{/if}
					</p>
					<a href={demo.play_url} target="_blank" rel="noopener noreferrer" class="btn">
						Launch {project.title} &nearr;
					</a>
				</div>
			{/if}
		{:else}
			<div class="launch-card">
				<p>This project doesn't have an interactive browser demo attached.</p>
				{#if project.live_url}
					<a href={project.live_url} target="_blank" rel="noopener noreferrer" class="btn">
						Visit Project &nearr;
					</a>
				{/if}
			</div>
		{/if}
	{/if}
</section>

<style>
	.back-link {
		display: inline-block;
		margin-bottom: 1.25rem;
		color: var(--text-muted);
	}

	.title-row {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		border-bottom: 2px solid var(--border);
		padding-bottom: 0.5rem;
		margin-bottom: 1rem;
	}

	.title-row h1 {
		border-bottom: none;
		margin: 0;
		padding: 0;
	}

	.header-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.description {
		color: var(--text-muted);
		margin-bottom: 1rem;
	}

	.meta {
		margin-bottom: 1.5rem;
	}

	.iframe-container {
		width: 100%;
		height: 70vh;
		min-height: 520px;
		border: 1px solid var(--border);
		border-radius: 10px;
		overflow: hidden;
		background: var(--surface);
	}

	iframe {
		width: 100%;
		height: 100%;
		border: none;
	}

	.launch-card {
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: 10px;
		padding: 2rem;
	}

	.launch-card h2 {
		margin-top: 0;
	}

	.launch-card p {
		color: var(--text-muted);
		margin-bottom: 1.25rem;
	}
</style>
