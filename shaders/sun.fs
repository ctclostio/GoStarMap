#version 330

// Fragment shader for photorealistic Sun rendering
// Inputs from vertex shader
in vec3 fragPosition;
in vec3 fragNormal;
in vec2 fragTexCoord;

// Output
out vec4 finalColor;

// Uniforms
uniform vec3 cameraPosition;
uniform float time;              // Animation time
uniform float sunRadius;         // Sun radius in world units

// Sun appearance parameters
const vec3 sunColorCore = vec3(1.0, 0.96, 0.72);      // Core color (blazing yellow-white)
const vec3 sunColorLimb = vec3(1.0, 0.56, 0.14);      // Limb color (deep orange)
const vec3 sunspotColor = vec3(0.32, 0.12, 0.03);     // Sunspot color (dark amber umbra)
const float sunTemperature = 5778.0;                   // Surface temperature in Kelvin
// Bloom post-processing was removed, so map intensity directly into LDR [0,1]
// to preserve granulation, sunspots, limb darkening, and chromosphere detail.
const float coreBrightness = 1.24;
const float limbBrightness = 0.72;

// Solar rotation (25 days = 2160000 seconds, scaled for visible animation)
const float solarRotationSpeed = 0.05;

// ============================================================================
// NOISE FUNCTIONS - GPU-side procedural texture generation
// ============================================================================

// Hash function returning pseudo-random gradient vectors in [-1, 1]
vec3 hash3(vec3 p) {
    p = vec3(dot(p, vec3(127.1, 311.7, 74.7)),
             dot(p, vec3(269.5, 183.3, 246.1)),
             dot(p, vec3(113.5, 271.9, 124.6)));
    return fract(sin(p) * 43758.5453123) * 2.0 - 1.0;
}

// 3D Perlin-like noise (smooth value noise)
float noise3D(vec3 p) {
    vec3 i = floor(p);
    vec3 f = fract(p);

    // Quintic interpolation for smoother results
    vec3 u = f * f * f * (f * (f * 6.0 - 15.0) + 10.0);

    // Sample 8 corners of cube
    float a = dot(hash3(i + vec3(0.0, 0.0, 0.0)), f - vec3(0.0, 0.0, 0.0));
    float b = dot(hash3(i + vec3(1.0, 0.0, 0.0)), f - vec3(1.0, 0.0, 0.0));
    float c = dot(hash3(i + vec3(0.0, 1.0, 0.0)), f - vec3(0.0, 1.0, 0.0));
    float d = dot(hash3(i + vec3(1.0, 1.0, 0.0)), f - vec3(1.0, 1.0, 0.0));
    float e = dot(hash3(i + vec3(0.0, 0.0, 1.0)), f - vec3(0.0, 0.0, 1.0));
    float f_val = dot(hash3(i + vec3(1.0, 0.0, 1.0)), f - vec3(1.0, 0.0, 1.0));
    float g = dot(hash3(i + vec3(0.0, 1.0, 1.0)), f - vec3(0.0, 1.0, 1.0));
    float h = dot(hash3(i + vec3(1.0, 1.0, 1.0)), f - vec3(1.0, 1.0, 1.0));

    // Trilinear interpolation
    return mix(mix(mix(a, b, u.x), mix(c, d, u.x), u.y),
               mix(mix(e, f_val, u.x), mix(g, h, u.x), u.y), u.z);
}

// Fractional Brownian Motion (fBm) - multiple octaves of noise
float fbm(vec3 p, int octaves) {
    float value = 0.0;
    float amplitude = 0.5;
    float frequency = 1.0;

    for (int i = 0; i < octaves; i++) {
        value += amplitude * noise3D(p * frequency);
        frequency *= 2.0;
        amplitude *= 0.5;
    }

    return value;
}

// Turbulence - absolute value of noise for sharper features
float turbulence(vec3 p, int octaves) {
    float value = 0.0;
    float amplitude = 0.5;
    float frequency = 1.0;

    for (int i = 0; i < octaves; i++) {
        value += amplitude * abs(noise3D(p * frequency));
        frequency *= 2.0;
        amplitude *= 0.5;
    }

    return value;
}

// ============================================================================
// SOLAR SURFACE FEATURES
// ============================================================================

// Solar granulation (convection cells) - creates mottled texture
float granulation(vec3 p) {
    // High-frequency noise for small convection cells
    float cells = fbm(p * 4.0, 4);

    // Add some larger scale variation
    cells += fbm(p * 2.0, 2) * 0.3;

    // Contrast enhancement
    cells = pow(cells * 0.5 + 0.5, 1.5);

    return cells;
}

// Solar rotation helper — undo solar rotation so surface features turn from
// +X towards +Z like the planets' orbits and spins do in render space.
vec3 rotateSolarPoint(vec3 p, float rotation) {
    float s = sin(rotation);
    float c = cos(rotation);
    return vec3(
        p.x * c + p.z * s,
        p.y,
        -p.x * s + p.z * c
    );
}

// Sunspot generation with penumbra and umbra
float sunspots(vec3 rotP) {
    // Large-scale noise for sunspot locations (low frequency)
    float spotNoise = fbm(rotP * 1.4, 3);

    // Create distinct spots using threshold
    float spots = smoothstep(0.24, 0.36, spotNoise);

    // Add smaller spots
    spots += smoothstep(0.32, 0.42, fbm(rotP * 2.8, 2)) * 0.45;

    // Penumbra (outer region) using turbulence
    float penumbra = turbulence(rotP * 3.0, 2) * 0.25;

    return clamp(spots + penumbra, 0.0, 1.0);
}

// ============================================================================
// MAIN SHADER
// ============================================================================

void main()
{
    // The Sun is a sphere centred on the origin, so its normal is the direction
    // of the surface point. fragNormal can't be used: DrawSphereEx emits no
    // per-vertex normals, so it is the same constant over the whole sphere.
    vec3 N = normalize(fragPosition);

    // View direction from surface to camera
    vec3 V = normalize(cameraPosition - fragPosition);

    // ========================================================================
    // LIMB DARKENING - Center of Sun is brighter than edges
    // ========================================================================
    // Physical basis: We see deeper (hotter) layers at center,
    // only cooler upper layers at limb
    // Use abs() so both hemispheres appear equally bright (Sun is self-luminous)
    float cosTheta = min(abs(dot(N, V)), 1.0);  // rounding can exceed 1.0, and pow() needs 1.0 - cosTheta >= 0

    // Limb darkening coefficient (tuned for luminous appearance without bloom)
    float solarLimb = mix(0.55, 1.0, pow(cosTheta, 0.65));

    // ========================================================================
    // PROCEDURAL SURFACE TEXTURE
    // ========================================================================
    // Convert world position to texture coordinates on sphere
    vec3 texCoord3D = normalize(fragPosition) * 2.0;

    // Solar rotation (apply to both granulation and sunspots so the whole
    // solar surface turns coherently)
    float rotation = time * solarRotationSpeed;
    vec3 rotTexCoord = rotateSolarPoint(texCoord3D, rotation);

    // 1. Solar granulation (convection cells)
    float granule = granulation(rotTexCoord);
    granule = clamp(granule * 0.26 + 0.78, 0.72, 1.05);

    // 2. Sunspots (darker regions)
    float spots = sunspots(rotTexCoord);

    // Combine granulation and sunspots
    float surfaceDetail = granule * (1.0 - spots * 0.58);

    // ========================================================================
    // COLOR COMPOSITION
    // ========================================================================
    // Interpolate between core and limb color based on viewing angle
    vec3 baseColor = mix(sunColorLimb, sunColorCore, pow(cosTheta, 0.55));

    // Apply surface details
    vec3 detailColor = mix(baseColor, sunspotColor, spots * 0.58);
    detailColor *= surfaceDetail;

    // Apply limb darkening
    vec3 finalSurfaceColor = detailColor * solarLimb;

    // ========================================================================
    // EMISSION & CHROMOSPHERE (LDR-mapped without bloom pipeline)
    // ========================================================================
    float emission = mix(limbBrightness, coreBrightness, pow(cosTheta, 0.45));

    // Add chromosphere glow at limb (reddish-orange glow at edges)
    float chromosphere = pow(1.0 - cosTheta, 3.0) * 0.65;
    vec3 chromosphereColor = vec3(1.0, 0.38, 0.14) * chromosphere;

    // Optional: Add subtle animation to granulation
    // This creates a slow "boiling" effect on the surface
    float animationOffset = sin(time * 0.6 + rotTexCoord.x * 3.0 + rotTexCoord.z * 2.0) * 0.015;

    // Final clamped LDR color
    vec3 color = finalSurfaceColor * emission + chromosphereColor + vec3(animationOffset);
    finalColor = vec4(clamp(color, 0.0, 1.0), 1.0);
}
