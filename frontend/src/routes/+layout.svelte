<script>
	import '../styles/main.css';

	let { data, children } = $props();
</script>

<header>
	<div class="header-inner">
		<a href="/" class="brand">{data.site.name}</a>
		<nav>
			<a href="/">About</a>
			<a href="/projects">Projects</a>
			<a href="/contact">Contact</a>
		</nav>
	</div>
</header>

<main>
	{@render children()}
</main>

<footer>
	<p>&copy; {new Date().getFullYear()} {data.site.author}. All rights reserved.</p>
</footer>

<style>
	header {
		padding: 1.1rem 2rem;
		background-color: var(--surface);
		border-bottom: 1px solid var(--border);
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.04);
	}

	.header-inner {
		max-width: 1080px;
		margin: 0 auto;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
	}

	.brand {
		font-weight: 700;
		font-size: 1.05rem;
		color: var(--text);
	}

	.brand:hover {
		color: var(--accent);
		text-decoration: none;
	}

	nav {
		display: flex;
		gap: 1.75rem;
	}

	nav a {
		color: var(--text-muted);
		font-weight: 500;
		transition: color 0.15s ease;
	}

	nav a:hover {
		color: var(--accent);
		text-decoration: none;
	}

	main {
		max-width: 1080px;
		margin: 2rem auto;
		padding: 0 2rem;
	}

	footer {
		text-align: center;
		margin-top: 4rem;
		padding: 2rem;
		color: var(--text-muted);
		font-size: 0.9rem;
	}
</style>
