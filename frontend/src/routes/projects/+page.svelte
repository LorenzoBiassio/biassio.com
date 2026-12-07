<script>
	let { data } = $props();

	let filter = $state('all'); // 'all' | 'demos' | 'compute'

	const kindLabels = {
		static: 'Static Demo',
		wasm: 'WASM',
		webgpu: 'WebGPU',
		fullstack: 'Fullstack Demo',
		external: 'External Demo'
	};

	let filteredProjects = $derived.by(() => {
		if (filter === 'demos') {
			return data.projects.filter((p) => Boolean(p.demo));
		}
		if (filter === 'compute') {
			return data.projects.filter(
				(p) =>
					p.demo &&
					(p.demo.kind === 'wasm' ||
						p.demo.kind === 'webgpu' ||
						p.demo.capabilities?.includes('wasm') ||
						p.demo.capabilities?.includes('webgpu'))
			);
		}
		return data.projects;
	});
</script>

<svelte:head>
	<title>{data.site.name} — Projects &amp; Demos</title>
	<meta name="description" content="Software projects and interactive tech demos." />
</svelte:head>

<section>
	<div class="section-header">
		<h1>Projects &amp; Demos</h1>
		<div class="filters" role="group" aria-label="Filter projects">
			<button class="filter-btn" class:active={filter === 'all'} onclick={() => (filter = 'all')}>
				All ({data.projects.length})
			</button>
			<button
				class="filter-btn"
				class:active={filter === 'demos'}
				onclick={() => (filter = 'demos')}
			>
				Interactive Demos ({data.projects.filter((p) => Boolean(p.demo)).length})
			</button>
			<button
				class="filter-btn"
				class:active={filter === 'compute'}
				onclick={() => (filter = 'compute')}
			>
				WASM / WebGPU
			</button>
		</div>
	</div>

	{#if data.error}
		<p class="notice error">{data.error}</p>
	{:else if filteredProjects.length === 0}
		<p class="empty">No matching projects or demos yet.</p>
	{:else}
		<div class="card-grid">
			{#each filteredProjects as project (project.slug)}
				<article class="card">
					<div class="card-top">
						<h2>{project.title}</h2>
						{#if project.demo}
							<span class="tag accent">{kindLabels[project.demo.kind] ?? project.demo.kind}</span>
						{/if}
					</div>

					<p class="description">{project.description}</p>

					{#if project.tags?.length || project.demo?.capabilities?.length}
						<div class="tag-list">
							{#each project.tags ?? [] as tag}
								<span class="tag">{tag}</span>
							{/each}
							{#each project.demo?.capabilities ?? [] as cap}
								<span class="tag accent">{cap}</span>
							{/each}
							{#if project.demo?.cross_origin_isolated}
								<span class="tag accent">COOP/COEP</span>
							{/if}
							{#if project.demo?.isolated_db}
								<span class="tag accent">SQLite</span>
							{/if}
						</div>
					{/if}

					<div class="card-actions">
						{#if project.demo}
							<a href={`/projects/${project.slug}`} class="btn">
								{project.demo.display === 'standalone' ? 'View & Launch' : 'Open Demo'} &rarr;
							</a>
						{/if}
						{#if project.live_url}
							<a
								href={project.live_url}
								target="_blank"
								rel="noopener noreferrer"
								class="btn secondary"
							>
								Live &nearr;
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
				</article>
			{/each}
		</div>
	{/if}
</section>

<style>
	.section-header {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: baseline;
		gap: 1rem;
		border-bottom: 2px solid var(--border);
		margin-bottom: 1.5rem;
		padding-bottom: 0.5rem;
	}

	.section-header h1 {
		border-bottom: none;
		margin-bottom: 0;
		padding-bottom: 0;
	}

	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}

	.filter-btn {
		background: var(--surface);
		color: var(--text-muted);
		border: 1px solid var(--border);
		border-radius: 999px;
		padding: 0.35rem 0.85rem;
		font-size: 0.85rem;
		font-weight: 500;
		cursor: pointer;
		transition: all 0.15s ease;
	}

	.filter-btn:hover {
		border-color: var(--accent);
		color: var(--accent);
	}

	.filter-btn.active {
		background: var(--accent);
		border-color: var(--accent);
		color: #fff;
	}

	.card-top {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 0.75rem;
	}

	.card-top h2 {
		margin: 0;
		font-size: 1.2rem;
		color: var(--text);
	}

	.description {
		margin: 0;
		flex-grow: 1;
		color: var(--text-muted);
	}

	.card-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-top: 0.5rem;
	}

	.empty {
		color: var(--text-muted);
	}
</style>
