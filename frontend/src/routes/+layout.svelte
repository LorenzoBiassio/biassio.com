<script>
  import '../styles/main.css';
</script>

<header>
  <nav>
    <a href="/">About</a>
    <a href="/projects">Projects</a>
    <a href="/demos">Demos</a>
    <a href="/contact">Contact</a>
  </nav>
</header>

<main>
  <slot />
</main>

<footer>
  <p>&copy; 2025 Your Name Here. All rights reserved.</p>
</footer>

<style>
  :global(body) {
    margin: 0;
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen, Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif;
    background-color: #f8f8f8;
    color: #333;
  }

  header {
    padding: 1.5rem 2rem;
    background-color: white;
    border-bottom: 1px solid #eaeaea;
    box-shadow: 0 2px 4px rgba(0,0,0,0.05);
  }

  nav {
    display: flex;
    justify-content: center;
    gap: 2rem;
  }

  nav a {
    text-decoration: none;
    color: #555;
    font-weight: 500;
    transition: color 0.2s;
  }

  nav a:hover {
    color: #0070f3;
  }

  main {
    max-width: 800px;
    margin: 2rem auto;
    padding: 0 2rem;
  }

  footer {
    text-align: center;
    margin-top: 4rem;
    padding: 2rem;
    color: #777;
    font-size: 0.9rem;
  }
</style>
