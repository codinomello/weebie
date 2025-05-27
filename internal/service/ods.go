package service

import (
	"errors"

	"github.com/codinomello/weebie/internal/domain"
)

type ODSService struct {
	odsList []domain.ODS
}

func NewODSService() *ODSService {
	return &ODSService{
		odsList: loadODSData(),
	}
}

func (c *ODSService) GetAllODS() []domain.ODS {
	return c.odsList
}

func (c *ODSService) GetODSByNumber(number int) (*domain.ODS, error) {
	for _, ods := range c.odsList {
		if ods.Number == number {
			return &ods, nil
		}
	}
	return nil, ErrODSNotFound
}

var ErrODSNotFound = errors.New("SDG not found")

func loadODSData() []domain.ODS {
	return []domain.ODS{
		{
			Number:      1,
			Title:       "Erradicação da Pobreza",
			Description: "Acabar com a pobreza em todas as suas formas, em todos os lugares",
			Emoji:       "",
			ImageURL:    "/images/ods/ods1.png",
			Targets: []string{
				"Até 2030, erradicar a pobreza extrema para todas as pessoas em todos os lugares",
				"Implementar sistemas de proteção social adequados",
			},
		},
		{
			Number:      2,
			Title:       "Fome Zero e Agricultura Sustentável",
			Description: "Acabar com a fome, alcançar a segurança alimentar e melhoria da nutrição e promover a agricultura sustentável",
			Emoji:       "",
			ImageURL:    "/images/ods/ods2.png",
			Targets: []string{
				"Até 2030, acabar com a fome e garantir o acesso de todas as pessoas a alimentos seguros, nutritivos e suficientes",
				"Duplicar a produtividade agrícola e a renda dos pequenos produtores de alimentos",
			},
		},
		{
			Number:      3,
			Title:       "Saúde e Bem-Estar",
			Description: "Assegurar uma vida saudável e promover o bem-estar para todos, em todas as idades",
			Emoji:       "",
			ImageURL:    "/images/ods/ods3.png",
			Targets: []string{
				"Reduzir a taxa de mortalidade materna global para menos de 70 mortes por 100.000 nascidos vivos",
				"Acabar com as epidemias de AIDS, tuberculose, malária e doenças tropicais negligenciadas",
			},
		},
		{
			Number:      4,
			Title:       "Educação de Qualidade",
			Description: "Assegurar a educação inclusiva e equitativa e de qualidade, e promover oportunidades de aprendizagem ao longo da vida para todos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods4.png",
			Targets: []string{
				"Garantir que todas as meninas e meninos completem o ensino primário e secundário gratuito, equitativo e de qualidade",
				"Aumentar o número de jovens e adultos com habilidades relevantes para emprego e empreendedorismo",
			},
		},
		{
			Number:      5,
			Title:       "Igualdade de Gênero",
			Description: "Alcançar a igualdade de gênero e empoderar todas as mulheres e meninas",
			Emoji:       "",
			ImageURL:    "/images/ods/ods5.png",
			Targets: []string{
				"Acabar com todas as formas de discriminação contra todas as mulheres e meninas em toda parte",
				"Eliminar todas as formas de violência contra todas as mulheres e meninas nas esferas públicas e privadas",
			},
		},
		{
			Number:      6,
			Title:       "Água Potável e Saneamento",
			Description: "Garantir disponibilidade e manejo sustentável da água e saneamento para todos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods6.png",
			Targets: []string{
				"Até 2030, alcançar o acesso universal e equitativo a água potável e segura para todos",
				"Melhorar a qualidade da água, reduzindo a poluição e eliminando despejo de produtos químicos perigosos",
			},
		},
		{
			Number:      7,
			Title:       "Energia Limpa e Acessível",
			Description: "Garantir acesso à energia barata, confiável, sustentável e renovável para todos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods7.png",
			Targets: []string{
				"Até 2030, assegurar o acesso universal, confiável, moderno e a preços acessíveis a serviços de energia",
				"Aumentar substancialmente a participação de energias renováveis na matriz energética global",
			},
		},
		{
			Number:      8,
			Title:       "Trabalho Decente e Crescimento Econômico",
			Description: "Promover o crescimento econômico sustentado, inclusivo e sustentável, emprego pleno e produtivo e trabalho decente para todos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods8.png",
			Targets: []string{
				"Sustentar o crescimento econômico per capita de acordo com as circunstâncias nacionais",
				"Promover políticas orientadas para o desenvolvimento que apoiem as atividades produtivas",
			},
		},
		{
			Number:      9,
			Title:       "Indústria, Inovação e Infraestrutura",
			Description: "Construir infraestruturas resilientes, promover a industrialização inclusiva e sustentável e fomentar a inovação",
			Emoji:       "",
			ImageURL:    "/images/ods/ods9.png",
			Targets: []string{
				"Desenvolver infraestrutura de qualidade, confiável, sustentável e resiliente",
				"Promover a industrialização inclusiva e sustentável e aumentar a participação da indústria no PIB",
			},
		},
		{
			Number:      10,
			Title:       "Redução das Desigualdades",
			Description: "Reduzir a desigualdade dentro dos países e entre eles",
			Emoji:       "",
			ImageURL:    "/images/ods/ods10.png",
			Targets: []string{
				"Até 2030, progressivamente alcançar e sustentar o crescimento da renda dos 40% da população mais pobre",
				"Garantir a igualdade de oportunidades e reduzir desigualdades de resultados",
			},
		},
		{
			Number:      11,
			Title:       "Cidades e Comunidades Sustentáveis",
			Description: "Tornar as cidades e os assentamentos humanos inclusivos, seguros, resilientes e sustentáveis",
			Emoji:       "",
			ImageURL:    "/images/ods/ods11.png",
			Targets: []string{
				"Até 2030, garantir o acesso de todos à habitação segura, adequada e a preço acessível",
				"Proporcionar acesso a sistemas de transporte seguros, acessíveis e sustentáveis para todos",
			},
		},
		{
			Number:      12,
			Title:       "Consumo e Produção Responsáveis",
			Description: "Assegurar padrões de produção e de consumo sustentáveis",
			Emoji:       "",
			ImageURL:    "/images/ods/ods12.png",
			Targets: []string{
				"Implementar o Plano Decenal de Programas sobre Produção e Consumo Sustentáveis",
				"Até 2030, reduzir pela metade o desperdício de alimentos per capita mundial",
			},
		},
		{
			Number:      13,
			Title:       "Ação Contra a Mudança Global do Clima",
			Description: "Tomar medidas urgentes para combater a mudança climática e seus impactos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods13.png",
			Targets: []string{
				"Reforçar a resiliência e a capacidade de adaptação a riscos relacionados ao clima",
				"Integrar medidas da mudança do clima nas políticas, estratégias e planejamentos nacionais",
			},
		},
		{
			Number:      14,
			Title:       "Vida na Água",
			Description: "Conservação e uso sustentável dos oceanos, dos mares e dos recursos marinhos",
			Emoji:       "",
			ImageURL:    "/images/ods/ods14.png",
			Targets: []string{
				"Até 2025, prevenir e reduzir significativamente a poluição marinha de todos os tipos",
				"Gerir de forma sustentável e proteger os ecossistemas marinhos e costeiros",
			},
		},
		{
			Number:      15,
			Title:       "Vida Terrestre",
			Description: "Proteger, recuperar e promover o uso sustentável dos ecossistemas terrestres",
			Emoji:       "",
			ImageURL:    "/images/ods/ods15.png",
			Targets: []string{
				"Até 2020, assegurar a conservação, recuperação e uso sustentável de ecossistemas terrestres",
				"Promover a implementação da gestão sustentável de todos os tipos de florestas",
			},
		},
		{
			Number:      16,
			Title:       "Paz, Justiça e Instituições Eficazes",
			Description: "Promover sociedades pacíficas e inclusivas para o desenvolvimento sustentável",
			Emoji:       "",
			ImageURL:    "/images/ods/ods16.png",
			Targets: []string{
				"Reduzir significativamente todas as formas de violência e as taxas de mortalidade relacionada",
				"Promover o Estado de Direito em nível nacional e internacional",
			},
		},
		{
			Number:      17,
			Title:       "Parcerias e Meios de Implementação",
			Description: "Fortalecer os meios de implementação e revitalizar a parceria global para o desenvolvimento sustentável",
			Emoji:       "",
			ImageURL:    "/images/ods/ods17.png",
			Targets: []string{
				"Fortalecer a mobilização de recursos internos para melhorar a capacidade nacional",
				"Aumentar o apoio internacional para a capacitação eficaz e direcionada nos países em desenvolvimento",
			},
		},
	}
}
