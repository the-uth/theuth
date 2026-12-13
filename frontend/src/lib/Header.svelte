<script>
  import Logo from './Logo.svelte';
  import { theme, toggleTheme } from './theme.svelte.js';

  let { children } = $props();
</script>

<header class="border-b border-g400">
  <div class="flex h-16 items-center justify-between px-6">
    <Logo />
    <nav class="flex items-center gap-2">
      {@render children?.()}
      <button
        type="button"
        class="btn btn-secondary w-10 px-0"
        onclick={toggleTheme}
        aria-label={theme.current === 'dark' ? 'Gündüz temasına geç' : 'Gece temasına geç'}
        title={theme.current === 'dark' ? 'Gündüz teması' : 'Gece teması'}
      >
        {#if theme.current === 'dark'}
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <circle cx="12" cy="12" r="4" />
            <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />
          </svg>
        {:else}
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />
          </svg>
        {/if}
      </button>
    </nav>
  </div>
</header>
