import type { EventResponse } from '@/api/schemas/event'

export const mockEvents: EventResponse[] = [
  {
    id: '1',
    ownerId: '2',
    slug: '2026',
    name: 'Niver 2026',
    overview: 'Vai ser meu aniversário em 01/12!!!',
    playlistUrl: 'https://open.spotify.com/playlist/086ph5MEzxyORHaF4F7zE0',
    startsAt: new Date(2026, 11, 1, 18, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 10, 15, 54, 18).toISOString(),
    updatedAt: new Date(2026, 10, 10, 15, 54, 18).toISOString(),
    location: {
      name: 'Shopping Eldourado',
      address: {
        city: 'São Paulo',
        state: 'São Paulo',
        street: 'Av. Rebouças',
        neighborhood: 'Pinheiros',
        number: '3970',
        zipCode: '05402600'
      },
      mapsUrl: 'https://maps.app.goo.gl/PPgD8ksWJCPJfHZX6',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4171.134351944802!2d-46.698587988591136!3d-23.572576578703707!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94ce57a2da1311d7%3A0x15c6c7f0360ece1a!2sShopping%20Eldorado!5e1!3m2!1sen!2sbr!4v1798587666266!5m2!1sen!2sbr'
    }
  },
  {
    id: '2',
    ownerId: '1',
    slug: 'halloween2025',
    name: '🎃 Halloween Casita',
    overview: null,
    playlistUrl: 'https://www.deezer.com/mx/playlist/13211475023',
    startsAt: new Date(2025, 9, 31, 20, 0, 0).toISOString(),
    createdAt: new Date(2025, 9, 3, 13, 35, 27).toISOString(),
    updatedAt: new Date(2025, 9, 3, 13, 35, 27).toISOString(),
    location: {
      name: 'Bosque Ribeirão',
      address: {
        city: 'Ribeirão Preto',
        state: 'São Paulo',
        street: 'Rua Tamandaré',
        neighborhood: 'Campos Elíseos',
        number: '390',
        zipCode: '14085070'
      },
      mapsUrl: 'https://maps.app.goo.gl/AR83eNXXjrMysL4j8',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4243.749920653245!2d-47.805964788651664!3d-21.170383880433523!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94b9bf01fb6cb447%3A0xba823d85028f01d!2sBosque%20Zoo%20F%C3%A1bio%20Barreto!5e1!3m2!1sen!2sbr!4v1798587810556!5m2!1sen!2sbr'
    }
  },
  {
    id: '3',
    ownerId: '1',
    slug: 'mequi1000',
    name: '🍔 Méqui 1000',
    overview: 'Nadaki',
    playlistUrl: null,
    startsAt: new Date(2027, 0, 5, 16, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 24, 14, 50, 0).toISOString(),
    updatedAt: new Date(2026, 10, 24, 14, 50, 0).toISOString(),
    location: {
      name: 'Méqui 1000',
      address: {
        city: 'São Paulo',
        state: 'São Paulo',
        street: 'Av. Paulista',
        neighborhood: 'Bela Vista',
        number: '1811',
        zipCode: '01311200'
      },
      mapsUrl: 'https://maps.app.goo.gl/Te3FhhmaFCNDmJTE9',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4171.521474176277!2d-46.660601288591046!3d-23.56038617871243!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94ce59dda627a4c1%3A0x5b2894a7ce278306!2sM%C3%A9qui%201000!5e1!3m2!1sen!2sbr!4v1798587886972!5m2!1sen!2sbr'
    }
  },
  {
    id: '4',
    ownerId: '4',
    slug: 'lespresidents',
    name: '🍽 Les Présidents',
    overview: 'Vamos comer no restaurante do Jacquin.',
    playlistUrl: null,
    startsAt: new Date(2027, 1, 20, 20, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 24, 18, 48, 0).toISOString(),
    updatedAt: new Date(2026, 10, 24, 18, 48, 0).toISOString(),
    location: {
      name: 'Les Présidents',
      address: {
        city: 'São Paulo',
        state: 'São Paulo',
        street: 'Rua da Consolação',
        neighborhood: 'Cerqueira César',
        number: '3527',
        zipCode: '01416001'
      },
      mapsUrl: 'https://maps.app.goo.gl/hzg6fvMqMCHGjdqK9',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4171.447852166726!2d-46.67266488859103!3d-23.562704978710492!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94ce59b6bad5b5ef%3A0x707ae3d07ddabc85!2sRestaurante%20Les%20Pr%C3%A9sidents%20-%20Chef%20Erick%20Jacquin!5e1!3m2!1sen!2sbr!4v1798587997948!5m2!1sen!2sbr'
    }
  },
  {
    id: '5',
    ownerId: '4',
    slug: 'nonnogrill',
    name: '🍖 Churrascaria Nonno Grill',
    overview: 'Não sei mais o que colocar nessa descrição, sinceramente.',
    playlistUrl: null,
    startsAt: new Date(2027, 3, 10, 19, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 25, 1, 55, 0).toISOString(),
    updatedAt: new Date(2026, 10, 25, 1, 55, 0).toISOString(),
    location: {
      name: 'NONNO GRILL CHURRASCARIA FRANCA SP',
      address: {
        city: 'Franca',
        state: 'São Paulo',
        street: 'Rua dos Pracinhas',
        neighborhood: 'Jardim Consolação',
        number: '375',
        zipCode: '14400120'
      },
      mapsUrl: 'https://maps.app.goo.gl/b5rbUeiV5HJLmGuY7',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4261.10011277391!2d-47.41011198866678!3d-20.557039180897515!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94b0a88632fbb293%3A0x1dc465696713b21b!2sNONNO%20GRILL%20CHURRASCARIA%20FRANCA%20SP!5e1!3m2!1sen!2sbr!4v1798588073350!5m2!1sen!2sbr'
    }
  },
  {
    id: '6',
    ownerId: '4',
    slug: 'amazonbowling',
    name: '🎳 Amazon Bowling (Boliche)',
    overview: '🎳 Vamos  conhecer como é jogar um pouco de boliche?',
    playlistUrl: null,
    startsAt: new Date(2026, 11, 20, 19, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 25, 2, 5, 0).toISOString(),
    updatedAt: new Date(2026, 10, 25, 2, 5, 0).toISOString(),
    location: {
      name: 'Amazon Bowling - Adrianópolis (Boliche)',
      address: {
        city: 'Manaus',
        state: 'Amazonas',
        street: 'Rua Belo Horizonte',
        neighborhood: 'Adrianópolis',
        number: '97',
        zipCode: '69057060'
      },
      mapsUrl: 'https://maps.app.goo.gl/b2dhE9zux1Q1iVmx6',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4544.207967773527!2d-60.01012728890546!3d-3.104444996858105!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x926c054dcee30f97%3A0xa59f703adf435dcf!2sAmazon%20Bowling%20-%20Adrian%C3%B3polis%20(Boliche)!5e1!3m2!1sen!2sbr!4v1798588132048!5m2!1sen!2sbr'
    }
  },
  {
    id: '7',
    ownerId: '4',
    slug: 'sesc2026',
    name: '🍴 Passear no SESC',
    overview: '🍴 Passear e comer cositas no SESC?',
    playlistUrl: null,
    startsAt: new Date(2026, 10, 28, 13, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 25, 2, 11, 0).toISOString(),
    updatedAt: new Date(2026, 10, 25, 2, 11, 0).toISOString(),
    location: {
      name: 'SESC Franca',
      address: {
        city: 'Franca',
        state: 'São Paulo',
        street: 'Av. Alonso Y Alonso',
        neighborhood: 'Jardim Piratininga II',
        number: '3071',
        zipCode: '14401426'
      },
      mapsUrl: 'https://maps.app.goo.gl/1iKYUvJC9qDfttd19',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4261.665764976625!2d-47.386804188666744!3d-20.53674828091338!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94b0a70002fe2881%3A0x3e1e446b333eeed1!2sSESC%20FRANCA!5e1!3m2!1sen!2sbr!4v1798588193947!5m2!1sen!2sbr'
    }
  },
  {
    id: '8',
    ownerId: '4',
    slug: 'shoppingestacao2026',
    name: '🛍 Shopping Estação',
    overview: 'Fazer compritas e conhecer o shopping temático 💞',
    playlistUrl: null,
    startsAt: new Date(2026, 5, 20, 19, 0, 0).toISOString(),
    createdAt: new Date(2026, 5, 1, 2, 19, 0).toISOString(),
    updatedAt: new Date(2026, 5, 1, 2, 19, 0).toISOString(),
    location: {
      name: 'Shopping Estação',
      address: {
        city: 'Curitiba',
        state: 'Paraná',
        street: 'Av. Sete de Setembro',
        neighborhood: 'Rebouças',
        number: '2775',
        zipCode: '80230010'
      },
      mapsUrl: 'https://maps.app.goo.gl/RJKwkGpvXwRWtCdb7',
      embedUrl:
        'https://www.google.com/maps/embed?pb=!1m18!1m12!1m3!1d4109.689123101153!2d-49.26807928853844!3d-25.43775797746286!2m3!1f0!2f0!3f0!3m2!1i1024!2i768!4f13.1!3m3!1m2!1s0x94dce468ed54b4bf%3A0x4f96264373029feb!2zU2hvcHBpbmcgRXN0YcOnw6Nv!5e1!3m2!1sen!2sbr!4v1798588262819!5m2!1sen!2sbr'
    }
  },
  {
    id: '9',
    ownerId: '4',
    slug: 'noitejogos',
    name: '🃏 Noite de Truco',
    overview: 'Vamos jogar Truco, ou Uno, ou... bingo',
    playlistUrl: null,
    startsAt: new Date(2026, 10, 29, 14, 0, 0).toISOString(),
    createdAt: new Date(2026, 10, 28, 1, 42, 0).toISOString(),
    updatedAt: new Date(2026, 10, 28, 1, 42, 0).toISOString(),
    location: {
      name: 'Minha Casa',
      address: {
        city: '',
        state: '',
        street: '',
        neighborhood: '',
        number: '',
        zipCode: ''
      },
      mapsUrl: '',
      embedUrl: ''
    }
  }
]
