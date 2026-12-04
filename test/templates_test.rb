# Offline tests for the job templates: render them like bosh does, with a
# fake link, and check the parts we wrote logic for.
require "minitest/autorun"
require "erb"
require "json"
require "yaml"

# Just enough of bosh's template context: p() with spec defaults, link().
class Render
  Instance = Struct.new(:index, :address)

  class Link
    attr_reader :instances

    def initialize(addresses, props)
      @instances = addresses.each_with_index.map { |a, i| Instance.new(i, a) }
      @props = props
    end

    def p(name)
      @props.fetch(name)
    end
  end

  def self.call(job, template, properties: {}, minio_ips: %w[10.0.0.1 10.0.0.2])
    new(job, properties, minio_ips).render(template)
  end

  def initialize(job, properties, minio_ips)
    @job = job
    defaults = YAML.load_file("jobs/#{job}/spec")["properties"]
                   .transform_values { |v| v["default"] }.compact
    @props = defaults.merge(properties)
    @link = Link.new(minio_ips, "port" => 9000, "root_user" => "admin", "root_password" => "s3cr3t")
  end

  def render(template)
    ERB.new(File.read("jobs/#{@job}/templates/#{template}"), nil, "-").result(binding)
  end

  def p(name)
    @props.fetch(name) { raise "property #{name} not set" }
  end

  def link(_name)
    @link
  end
end

class MinioServerBpmTest < Minitest::Test
  def bpm(props = {}, minio_ips: %w[10.0.0.1 10.0.0.2])
    YAML.safe_load(Render.call("minio-server", "bpm.yml.erb", properties: { "root_password" => "pw" }.merge(props), minio_ips: minio_ips))
  end

  # MinIO rejects a URL-style drive when it is the only one.
  def test_single_node_uses_a_plain_path
    args = bpm({}, minio_ips: %w[10.0.0.1])["processes"][0]["args"]
    assert_equal ["server", "/var/vcap/store/minio-server"], args.first(2)
  end

  def test_every_peer_is_a_drive
    args = bpm["processes"][0]["args"]
    assert_includes args, "http://10.0.0.1:9000/var/vcap/store/minio-server"
    assert_includes args, "http://10.0.0.2:9000/var/vcap/store/minio-server"
  end

  def test_root_drive_check_stays_on_by_default
    refute bpm["processes"][0]["env"].key?("MINIO_CI_CD")
  end

  def test_allow_root_drive_sets_ci_cd
    assert_equal "on", bpm("allow_root_drive" => true)["processes"][0]["env"]["MINIO_CI_CD"]
  end

  def test_password_with_yaml_specials_survives
    assert_equal 'a: "b', bpm("root_password" => 'a: "b')["processes"][0]["env"]["MINIO_ROOT_PASSWORD"]
  end
end

class SmokeTestsRunTest < Minitest::Test
  def run_script
    Render.call("smoke-tests", "run.erb", properties: { "cf_api" => "https://api.x.io", "cf_password" => "pw" })
  end

  def test_app_gets_every_node
    assert_includes run_script, "MINIO_URLS=http://10.0.0.1:9000,http://10.0.0.2:9000"
  end

  def test_asg_opens_every_node
    rules = JSON.parse(run_script[/^\[.*\]$/])
    assert_equal %w[10.0.0.1 10.0.0.2], rules.map { |r| r["destination"] }
  end
end
