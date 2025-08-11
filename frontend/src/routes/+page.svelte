<svelte:head>
  <title>About Me - Portfolio</title>
  <meta name="description" content="Personal portfolio and hub for my projects and demos." />
</svelte:head>

<section>
  <h1>About Me</h1>
  <p>
    Welcome to my digital space! I am a passionate software engineer with a love for building elegant and efficient solutions.
  </p>
  <p>
    This website serves as a central hub for my projects, experiments, and thoughts related to technology and beyond. It is built with Go on the backend and SvelteKit on the frontend, a combination I chose to demonstrate a modern, decoupled web architecture.
  </p>
  <p>
    Feel free to explore my <a href="/projects">projects</a> or check out some live <a href="/demos">demos</a>. If you'd like to get in touch, please visit the <a href="/contact">contact page</a>.
  </p>
</section>

<style>
  h1 {
    color: #0070f3;
    border-bottom: 2px solid #eaeaea;
    padding-bottom: 0.5rem;
    margin-bottom: 1.5rem;
  }

  p {
    line-height: 1.7;
    margin-bottom: 1rem;
  }

  a {
    color: #0070f3;
    text-decoration: none;
  }

  a:hover {
    text-decoration: underline;
  }
</style>
