<template>
  <RouterView />
</template>

<style>
@import 'tailwindcss';

@font-face {
  font-family: 'Sora';
  src: url('./ui/fuentes/sora-variable.woff2') format('woff2');
  font-weight: 100 800;
  font-display: swap;
}

@theme {
  --font-sans: 'Sora', ui-sans-serif, system-ui, sans-serif;
  --color-noche: #0b1f3a;
  --color-ruta: #16325c;
  --color-amanecer: #ff7a1a;
  --color-ambar: #ffb347;
  --color-arena: #f6f4ef;
  --color-niebla: #a8b5c6;
  --color-quemado: #b74900;

  --animate-amanecer: amanecer 0.9s 0.1s both cubic-bezier(0.16, 1, 0.3, 1);
  --animate-boleto: boleto 0.8s 0.2s both cubic-bezier(0.16, 1, 0.3, 1);
  --animate-carretera: carretera 1.6s linear infinite;
  --animate-flotar: flotar 6s ease-in-out infinite;

  @keyframes amanecer {
    from {
      transform: translateY(60%) scale(0.85);
      opacity: 0;
    }
  }
  @keyframes boleto {
    from {
      transform: translateY(40px) rotate(-12deg);
      opacity: 0;
    }
  }
  @keyframes carretera {
    to {
      stroke-dashoffset: -40;
    }
  }
  @keyframes flotar {
    50% {
      transform: translateY(-8px);
    }
  }
}

@layer base {
  body {
    @apply bg-arena font-sans text-noche antialiased;
  }
  ::selection {
    @apply bg-amanecer text-noche;
  }
  :where(a, button, summary):focus-visible {
    @apply outline-3 outline-offset-4 outline-amanecer;
  }
  :where(input):focus-visible {
    @apply outline-2 outline-offset-2 outline-quemado;
  }
}

@media (prefers-reduced-motion: reduce) {
  *,
  *::before,
  *::after {
    animation-duration: 0.01ms !important;
    animation-iteration-count: 1 !important;
  }
}
</style>
