<script>
	let { data } = $props();
</script>

<svelte:head>
	<title>{data.site.name} — About</title>
	<meta name="description" content={data.site.tagline} />
</svelte:head>

<section class="about">
	<h1>{data.site.author}</h1>
	<p class="tagline">{data.site.tagline}</p>

	{#each data.site.bio as paragraph}
		<p>{paragraph}</p>
	{/each}

	<div class="actions">
		<a href="/projects" class="btn">Explore Projects &amp; Demos &rarr;</a>
		{#each data.site.links as link}
			<a
				href={link.url}
				class="btn secondary"
				target={link.url.startsWith('http') || link.url.startsWith('/go/') ? '_blank' : undefined}
				rel="noopener noreferrer"
			>
				{link.label} &nearr;
			</a>
		{/each}
	</div>
</section>

<style>
	.about {
		max-width: 720px;
	}

	.tagline {
		font-size: 1.15rem;
		color: var(--text-muted);
		margin-bottom: 1.5rem;
	}

	p {
		line-height: 1.75;
		margin-bottom: 1rem;
	}

	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		margin-top: 2rem;
	}
</style>
