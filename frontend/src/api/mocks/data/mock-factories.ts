import type { EventMemberView, EventRole } from '@/api/schemas/event-member'

const firstNames = [
  'Josh',
  'Ana',
  'Lucas',
  'Mariana',
  'Pedro',
  'Julia',
  'Gabriel',
  'Beatriz',
  'Rafael',
  'Camila',
  'Felipe',
  'Larissa',
  'Matheus',
  'Isabela',
  'Bruno',
  'Sofia',
  'Vinicius',
  'Laura',
  'Eduardo',
  'Manuela',
  'Gustavo',
  'Clara',
  'Henrique',
  'Alice',
  'Leonardo',
  'Valentina',
  'Daniel',
  'Helena',
  'Caio',
  'Livia'
]

const lastNames = [
  'Mendes',
  'Silva',
  'Oliveira',
  'Santos',
  'Costa',
  'Pereira',
  'Rodrigues',
  'Almeida',
  'Nascimento',
  'Lima',
  'Carvalho',
  'Gomes',
  'Martins',
  'Araujo',
  'Ribeiro'
]

const bios = [
  'Amo ir em eventos!',
  'Sempre animado para uma festa 🎉',
  'Vivendo um dia de cada vez.',
  'Música, amigos e boas histórias.',
  'Só quero saber onde vai ser a comida.',
  'Gosto de conhecer lugares novos!',
  'Um café e uma boa conversa ☕',
  'A vida é melhor com amigos.',
  null,
  null,
  'Colecionando bons momentos.',
  'Sempre pronto para a próxima aventura!'
]

const rsvpStatuses = [
  'confirmed',
  'confirmed',
  'confirmed',
  'pending',
  'pending',
  'declined'
] as const

/**
 * Creates a deterministic list of mock event members.
 *
 * Generates pseudo users on the fly without adding them to `mockUsers`.
 * Each member receives a generated identity, role, RSVP status, and
 * timestamps.
 *
 * @param count Number of members to generate.
 * @param seed Numeric offset used to generate distinct, reproducible mock data.
 * @returns An array of mock event members.
 *
 * @remarks
 * Generated members can have the `member`, `organizer`, or `viewer` roles.
 * The `owner` role is excluded because event ownership is represented by another field.
 */
export function createMockMembers(eventId: string, count: number, seed: number): EventMemberView[] {
  return Array.from({ length: count }, (_, index) => {
    const number = seed + index

    const firstName = firstNames[number % firstNames.length]
    const lastName = lastNames[Math.floor(number / firstNames.length) % lastNames.length]
    const username = `${firstName}${lastName}${number}`.toLowerCase()

    let role: EventRole = 'member'
    if (index % 13 === 0 && index !== 0) {
      role = 'viewer'
    }

    const createdAt = new Date(2025, 0, 1 + (number % 300), 10, 0, 0).toISOString()
    const userId = String(1000 + number)
    const addedAt = new Date(
      2026,
      10,
      1 + (index % 27),
      8 + (index % 12),
      (index * 7) % 60,
      0
    ).toISOString()

    return {
      eventId: eventId,
      userId: userId,
      addedAt: addedAt,
      role: role,
      rsvpStatus: rsvpStatuses[number % rsvpStatuses.length],
      user: {
        id: userId,
        username: username,
        displayName: `${firstName} ${lastName}`,
        bio: bios[number % bios.length],
        createdAt,
        updatedAt: createdAt
      },
      updatedAt: addedAt
    }
  })
}
