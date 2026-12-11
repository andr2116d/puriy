<script setup lang="ts">
import { versionTerminos } from '../dominio/registro'
</script>

<template>
  <main class="mx-auto grid max-w-2xl gap-6 px-6 py-12 text-sm leading-relaxed text-noche/80">
    <h1 class="text-3xl font-medium tracking-tighter text-noche">
      Términos y política de privacidad
    </h1>
    <p class="text-xs text-noche/60">
      Versión {{ versionTerminos }}
    </p>
    <section class="grid gap-2">
      <h2 class="text-lg font-medium text-noche">
        Tu cuenta
      </h2>
      <p>
        La cuenta es personal. Los datos que registras deben ser tuyos y estar al día, porque con ellos se emite cada
        boleto. Cuida tu contraseña: lo que se haga con tu cuenta se toma como hecho por ti.
      </p>
    </section>
    <section class="grid gap-2">
      <h2 class="text-lg font-medium text-noche">
        Qué datos guardamos y para qué
      </h2>
      <p>
        Guardamos tus nombres, apellidos, documento, celular y correo para vender tus pasajes, emitir tus comprobantes,
        avisarte cambios de tus viajes y mostrarte tus compras. El documento se guarda cifrado y solo se usa para
        identificarte en el embarque y en los comprobantes.
      </p>
    </section>
    <section class="grid gap-2">
      <h2 class="text-lg font-medium text-noche">
        Tus derechos
      </h2>
      <p>
        Puedes pedir ver, corregir o borrar tus datos escribiendo desde el correo de tu cuenta. Las compras ya hechas se
        conservan el tiempo que exige la ley para los comprobantes.
      </p>
    </section>
  </main>
</template>
