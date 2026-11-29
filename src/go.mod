module github.com/opennox/opennox/v1

go 1.27.4

toolchain go1.27.4

require (
	github.com/fxamacker/cbor/v2 v2.7.0
	github.com/icza/bitio v1.1.0
	github.com/opennox/libs v0.0.0-20241214142037-24bbb986fab8
	github.com/opennox/lobby v0.0.0-20241128123353-7ecb87bee49a
	github.com/opennox/nat v0.3.1
	github.com/opennox/noxcrypt v0.1.0
	github.com/opennox/noxscript/ns v1.0.3
	github.com/opennox/noxscript/ns/v3 v3.4.8
	github.com/opennox/noxscript/ns/v4 v4.25.0
	github.com/opennox/vqa-decode v0.0.0-20241130133745-a9e41b67fb2d
	github.com/opennox/xwis v0.1.1
	github.com/prometheus/client_golang v1.20.5
	github.com/shoenig/test v1.12.0
	github.com/spf13/cobra v1.8.1
	github.com/spf13/viper v1.19.0
	github.com/stretchr/testify v1.10.0
	github.com/szhublox/opennoxcontrol v0.0.0-20211214215120-c4bc4281312f
	github.com/tawesoft/golib/v2 v2.6.1
	github.com/timshannon/go-openal v0.0.0-20170220204755-e0ed4c67cffe
	github.com/youpy/go-wav v0.3.2
	golang.org/x/crypto v0.53.0
	golang.org/x/exp v0.0.0-20241108190413-2d47ceb2692f
	golang.org/x/image v0.43.0
	golang.org/x/mod v0.36.0
	golang.org/x/sync v0.21.0
	golang.org/x/sys v0.46.0
	golang.org/x/tools v0.45.0
	gopkg.in/yaml.v2 v2.4.0
)

require (
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/JoshuaDoes/adpcm-go v0.0.0-20190311011514-2274d526c08b // indirect
	github.com/alessio/shellescape v1.4.1 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/fsnotify/fsnotify v1.7.0 // indirect
	github.com/go-gl/gl v0.0.0-20211210172815-726fda9656d6 // indirect
	github.com/google/go-cmp v0.6.0 // indirect
	github.com/hashicorp/hcl v1.0.0 // indirect
	github.com/huin/goupnp v1.3.0 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/jpillora/backoff v1.0.0 // indirect
	github.com/julienschmidt/httprouter v1.3.0 // indirect
	github.com/klauspost/compress v1.17.9 // indirect
	github.com/magiconair/properties v1.8.7 // indirect
	github.com/mitchellh/mapstructure v1.5.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/opennox/noxscript/eud/v171 v171.3.5 // indirect
	github.com/pelletier/go-toml/v2 v2.2.2 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	github.com/prometheus/client_model v0.6.1 // indirect
	github.com/prometheus/common v0.55.0 // indirect
	github.com/prometheus/procfs v0.15.1 // indirect
	github.com/sagikazarmark/locafero v0.4.0 // indirect
	github.com/sagikazarmark/slog-shim v0.1.0 // indirect
	github.com/sourcegraph/conc v0.3.0 // indirect
	github.com/spf13/afero v1.11.0 // indirect
	github.com/spf13/cast v1.6.0 // indirect
	github.com/spf13/pflag v1.0.5 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	github.com/traefik/yaegi v0.16.2-0.20240730175404-e686f55767b9 // indirect
	github.com/veandco/go-sdl2 v0.5.0-alpha.4 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	github.com/youpy/go-riff v0.1.0 // indirect
	github.com/yuin/gopher-lua v0.0.0-20220504180219-658193537a64 // indirect
	github.com/zaf/g711 v0.0.0-20190814101024-76a4a538f52b // indirect
	go.uber.org/multierr v1.11.0 // indirect
	golang.org/x/text v0.38.0 // indirect
	google.golang.org/protobuf v1.34.2 // indirect
	gopkg.in/ini.v1 v1.67.0 // indirect
	gopkg.in/irc.v3 v3.1.4 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace github.com/timshannon/go-openal => ./third_party/go-openal

replace github.com/opennox/xwis v0.1.1 => ./third_party/xwis
